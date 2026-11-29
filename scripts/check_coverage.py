"""Enforce complete executable-line coverage of the Bash CLI."""
import sys
import xml.etree.ElementTree as ET
from pathlib import Path


def main():
    reports = list(Path(sys.argv[1]).rglob("cobertura.xml"))
    if not reports:
        raise SystemExit("No coverage report generated")
    hits = {}
    for report in reports:
        for item in ET.parse(report).findall(".//class"):
            if Path(item.attrib.get("filename", "")).name != "git-suggest-version":
                continue
            for line in item.findall("./lines/line"):
                number = int(line.attrib["number"])
                hits[number] = max(hits.get(number, 0), int(line.attrib["hits"]))
    if not hits:
        raise SystemExit("No CLI executable lines measured")
    missing = sorted(number for number, count in hits.items() if not count)
    print(f"CLI line coverage: {len(hits) - len(missing)}/{len(hits)}")
    if missing:
        raise SystemExit(f"Uncovered lines: {missing}")
    print("CLI executable-line coverage: 100%")


if __name__ == "__main__":
    main()
