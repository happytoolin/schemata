#!/usr/bin/env python3
"""Writes the share images of the speed comparison.

Usage: share-images.py SCHEMA.json

The argument is the same median file as for speed-charts.py. The script uses
the charts of speed-charts.py, so the card gives the same numbers as
docs/benchmarks/speed.md. It writes a 1200x675 card, in a light and a dark
version, to docs/images/share. The cards use plain words and leave
out the benchmark names and settings.

To make a PNG at twice the size, open a card in a browser, for example:

  chrome --headless=new --window-size=1200,675 --force-device-scale-factor=2 \\
    --screenshot=card.png file:///absolute/path/to/card.svg
"""

import importlib.util
import pathlib
import sys



def load_charts():
    path = pathlib.Path(__file__).with_name("speed-charts.py")
    spec = importlib.util.spec_from_file_location("speed_charts", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


charts = load_charts()

OUT = charts.IMAGES / "share"
HEIGHT = 675


def main():
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    schema_meta, schema = charts.load(sys.argv[1])
    OUT.mkdir(exist_ok=True)
    for theme in ("light", "dark"):
        cards = {
            "schemata-json-schema": charts.schema_summary_chart(schema_meta, schema, theme, HEIGHT, issues=False),
        }
        for name, content in cards.items():
            (OUT / f"{name}-{theme}.svg").write_text(content)


if __name__ == "__main__":
    main()
