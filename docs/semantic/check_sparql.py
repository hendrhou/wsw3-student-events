import re
from pathlib import Path
from rdflib import Graph

base = Path("services/semantic-service/internal")
graph = Graph()

graph.parse(base / "ontology/campus-pulse.ttl")
graph.parse(base / "ontology/seed-events.ttl")

source = (base / "sparql/queries.go").read_text(encoding="utf-8")
prefixes = re.search(r"const Prefixes = `([^`]+)`", source).group(1)

cases = [
    ("RecommendationsForUser",
     "https://campus-pulse.ufp.pt/users/usr_vitor", 3),
    ("SearchInterests", "sparql", 1),
    ("EventsByTopic",
     "https://campus-pulse.ufp.pt/ontology#LinkedData", 2),
    ("TopicsForEvent",
     "https://campus-pulse.ufp.pt/events/evt-sparql", 3),
    ("UserInterestLabels",
     "https://campus-pulse.ufp.pt/users/usr_vitor", 2),
]

failures = 0

for name, parameter, expected in cases:
    pattern = rf"func {name}\([^)]*\).*?fmt\.Sprintf\(`([^`]+)`"
    template = re.search(pattern, source, re.S).group(1)
    query = prefixes + template.replace("%s", parameter)

    rows = list(graph.query(query))
    passed = len(rows) == expected

    if name == "RecommendationsForUser":
        expected_events = {
            "evt-sparql",
            "evt-vc-talk",
            "evt-hackathon",
        }
        actual_events = {
            str(row[0]).rsplit("/", 1)[-1]
            for row in rows
        }
        passed = passed and actual_events == expected_events
        print(f"Expected events: {expected_events}")
        print(f"Actual events:   {actual_events}")

    print(f"\n[{'OK' if passed else 'MISS'}] {name}")
    print(f"Expected: {expected}, Actual: {len(rows)}")

    for row in rows:
        print(tuple(str(value) for value in row))

    failures += not passed

print(f"\n{failures} failed SPARQL checks")
raise SystemExit(1 if failures else 0)
