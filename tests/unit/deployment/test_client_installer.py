"""Run the login-page installation entry against an isolated employee profile."""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import zipfile

import pytest

from octop.infra.setup.desktop_release import configured_installer


@pytest.mark.skipif(sys.platform not in {"darwin", "win32"}, reason="Native installer entry")
def test_installer_sets_company_and_preserves_unrelated_preferences(tmp_path):
    windows = sys.platform == "win32"
    origin = "https://company.example.test"
    native = tmp_path / ("installer.exe" if windows else "installer.dmg")
    profile = tmp_path / "employee profile"
    env = {**os.environ, "MOSSWORK_HOME": str(profile)}
    if windows:
        # A harmless executable exercises the dispatch without installing software.
        shutil.copyfile(shutil.which("whoami.exe"), native)
    else:
        native.write_bytes(b"sample dmg")
        opener = tmp_path / "open"
        opener.write_text('#!/bin/sh\ncmp "$1" "$ORIGINAL_DMG"\n')
        opener.chmod(0o755)
        env.update(PATH=str(tmp_path) + os.pathsep + env["PATH"], ORIGINAL_DMG=str(native))

    bundle = tmp_path / "company.zip"
    with bundle.open("wb") as stream:
        stream.writelines(configured_installer(native, origin))
    extracted = tmp_path / "employee download"
    if windows:
        with zipfile.ZipFile(bundle) as archive:
            archive.extractall(extracted)
        command = ["cmd.exe", "/d", "/c", "Install.cmd"]
    else:
        subprocess.run(["ditto", "-x", "-k", bundle, extracted], check=True)
        command = [str(extracted / "mosswork-install" / "Install.command")]

    settings = profile / "desktop-settings.json"
    for saved in (None, "https://previous.example.test", origin):
        if saved:
            settings.write_text(
                json.dumps(
                    {
                        "companyUrl": saved,
                        "companyRemember": True,
                        "companyAccountLogin": True,
                        "locale": "en",
                    }
                ),
                encoding="utf-8",
            )
        subprocess.run(
            command,
            cwd=extracted / "mosswork-install",
            env=env,
            check=True,
            timeout=30,
            stdin=subprocess.DEVNULL,
            capture_output=True,
        )
        result = json.loads(settings.read_text(encoding="utf-8"))
        assert result["connectionMode"] == "company"
        assert result["companyUrl"] == origin
        assert result["companyRemember"] is (saved == origin)
        assert result["companyAccountLogin"] is (saved == origin)
        if saved:
            assert result["locale"] == "en"
