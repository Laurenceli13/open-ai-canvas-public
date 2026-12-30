#!/usr/bin/env python3
"""Write third-party notices for bundled OmniBoard workflow content."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
CATALOG = ROOT / "backend" / "builtin" / "omniboard" / "catalog.json"
OUTPUTS = [
    ROOT / "THIRD_PARTY_NOTICES.md",
    ROOT / "backend" / "builtin" / "omniboard" / "THIRD_PARTY_NOTICES.md",
]


def main() -> None:
    catalog = json.loads(CATALOG.read_text(encoding="utf-8"))
    license_text = re.sub(r"\n{3,}", "\n\n", str(catalog["licenseText"]).replace("\r\n", "\n").strip())
    repos = "\n".join(f"- `{item['repo']}`: https://github.com/aimerfeng/{item['repo']}" for item in catalog["items"])
    notice = (
        "# Third-Party Notices\n\n"
        "## OmniBoard workflow content\n\n"
        "The bundled industry workflow skills and canvas templates are adapted from the public "
        "`aimerfeng/omniboard-*` repositories listed below. The original content is licensed under "
        "the MIT License. Public-facing names and descriptions are adapted for this product; the "
        "original attribution and license remain available in this repository notice, and "
        "administrator views show the source attribution.\n\n"
        "```text\n"
        f"{license_text}\n"
        "```\n\n"
        "## Source repositories\n\n"
        f"{repos}\n"
    )
    for output in OUTPUTS:
        output.write_text(notice, encoding="utf-8")
    print(f"wrote {len(OUTPUTS)} notices with {len(catalog['items'])} source repositories")


if __name__ == "__main__":
    main()
