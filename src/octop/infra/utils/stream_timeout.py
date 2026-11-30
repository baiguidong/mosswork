"""Bound idle waits without imposing a total duration on active streams."""

from __future__ import annotations

import asyncio
from collections.abc import AsyncIterator


class StreamTimeout(TimeoutError):
    def __init__(self, stage: str, seconds: float) -> None:
        self.stage, self.seconds = stage, seconds
        super().__init__(f"{stage} timed out after {seconds:g}s")


async def bounded_stream[T](
    stream: AsyncIterator[T], *, stage: str, first: float, idle: float
) -> AsyncIterator[T]:
    # Closing on disconnect releases provider connections and reservations.
    try:
        received = False
        while True:
            seconds = idle if received else first
            timer = asyncio.timeout(seconds)
            try:
                async with timer:
                    value = await anext(stream)
            except StopAsyncIteration:
                return
            except TimeoutError as exc:
                if not timer.expired():
                    raise
                raise StreamTimeout(
                    f"{stage}.{'idle' if received else 'first_byte'}", seconds
                ) from exc
            received = True
            yield value
    finally:
        close = getattr(stream, "aclose", None)
        if close is not None:
            await close()
