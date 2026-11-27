"""Resolve enterprise desktop installer files supplied by a server deployment."""

from __future__ import annotations

import io
import os
import zipfile
from collections.abc import Buffer, Iterator
from pathlib import Path

from octop.config import MossworkConfig
from octop.infra.errors import ErrorCode, MossworkError

INSTALLER_FILENAMES = {
    "windows": "mosswork-company-windows-amd64-{version}.exe",
    "macos": "mosswork-company-macos-arm64-{version}.dmg",
}


def installer_path(config: MossworkConfig, home: Path, version: str, platform: str) -> Path:
    """Locate one published installer from the server's version-matched pair."""
    source = home / Path(config.enterprise_release_source).expanduser()
    path = source / INSTALLER_FILENAMES[platform].format(version=version)
    if path.is_symlink() or not path.is_file():
        raise MossworkError.localized(ErrorCode.NOT_FOUND)
    return path


class _ZipOutput(io.RawIOBase):
    """Non-seekable ZIP output, drained after each installer chunk."""

    def __init__(self) -> None:
        self.pending = bytearray()

    def write(self, data: Buffer, /) -> int:
        view = memoryview(data)
        self.pending.extend(view)
        return view.nbytes

    def drain(self) -> bytes:
        data = bytes(self.pending)
        self.pending.clear()
        return data


def configured_installer(path: Path, origin: str) -> Iterator[bytes]:
    """Stream the original native installer and per-user provisioning files."""
    windows = path.suffix == ".exe"
    entry = "Install.cmd" if windows else "Install.command"
    launcher = (Path(__file__).with_name("client_installer") / entry).read_text(encoding="utf-8")
    info = zipfile.ZipInfo(entry)
    info.create_system = 3
    info.external_attr = 0o100755 << 16
    output = _ZipOutput()
    with path.open("rb") as source, zipfile.ZipFile(output, "w") as archive:
        archive.writestr(info, launcher.replace("\n", "\r\n") if windows else launcher)
        archive.writestr("payload/server-url.txt", origin + "\n")
        native = zipfile.ZipInfo(f"payload/mosswork{path.suffix}")
        native.file_size = os.fstat(source.fileno()).st_size
        with archive.open(native, "w") as payload:
            yield output.drain()
            while chunk := source.read(1024 * 1024):
                payload.write(chunk)
                yield output.drain()
    yield output.drain()
