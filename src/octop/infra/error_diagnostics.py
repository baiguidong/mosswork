"""Local error records; no telemetry, request bodies, headers or frame locals."""

from __future__ import annotations

import logging
import uuid
from collections import deque
from contextvars import ContextVar
from typing import Any

from octop.infra.utils.log_redaction import DiagnosticFormatter

request_id: ContextVar[str] = ContextVar("error_request_id", default="")


class ErrorDiagnostics(logging.Handler):
    """Keep recent failures in memory; rotating logs retain the full formatted record."""

    def __init__(self) -> None:
        super().__init__(logging.WARNING)
        self.records: deque[dict[str, Any]] = deque(maxlen=200)
        self.setFormatter(DiagnosticFormatter("%(message)s"))

    def emit(self, record: logging.LogRecord) -> None:
        if record.levelno < logging.ERROR and not record.exc_info:
            return
        diagnostic_id = getattr(record, "diagnostic_id", None) or uuid.uuid4().hex
        record.diagnostic_id = diagnostic_id
        text = self.format(record)
        limit = 256 * 1024
        self.records.append(
            {
                "diagnostic_id": diagnostic_id,
                "request_id": getattr(record, "error_request_id", request_id.get()),
                "timestamp": record.created,
                "logger": record.name,
                "level": record.levelname,
                "text": text[-limit:],
                "truncated": len(text) > limit,
            }
        )

    def snapshot(self) -> list[dict[str, Any]]:
        self.acquire()
        try:
            return list(reversed(self.records))
        finally:
            self.release()


errors = ErrorDiagnostics()


def install_error_diagnostics() -> None:
    root = logging.getLogger()
    if errors not in root.handlers:
        root.addHandler(errors)


def log_exception(
    logger: logging.Logger, message: str, exc: BaseException, *, identifier: str | None = None
) -> str:
    """Return a safe identifier while retaining the original exception chain locally."""
    diagnostic_id = uuid.uuid4().hex
    logger.error(
        "%s diagnostic_id=%s request_id=%s",
        message,
        diagnostic_id,
        identifier if identifier is not None else request_id.get(),
        exc_info=(type(exc), exc, exc.__traceback__),
        extra={
            "diagnostic_id": diagnostic_id,
            "error_request_id": identifier if identifier is not None else request_id.get(),
        },
    )
    return diagnostic_id
