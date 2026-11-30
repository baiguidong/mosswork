"""Attach an error lookup id to HTTP responses, including streaming responses."""

from __future__ import annotations

import uuid

from starlette.types import ASGIApp, Message, Receive, Scope, Send

from octop.infra.error_diagnostics import request_id


class ErrorContextMiddleware:
    def __init__(self, app: ASGIApp) -> None:
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send) -> None:
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        identifier = uuid.uuid4().hex
        scope.setdefault("state", {})["error_request_id"] = identifier
        token = request_id.set(identifier)

        async def response(message: Message) -> None:
            if message["type"] == "http.response.start":
                message.setdefault("headers", []).append(
                    (b"x-mosswork-request-id", identifier.encode("ascii"))
                )
            await send(message)

        try:
            await self.app(scope, receive, response)
        finally:
            request_id.reset(token)
