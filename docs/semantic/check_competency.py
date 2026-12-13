import re
from pathlib import Path
from rdflib import Graph

base = Path("services/semantic-service/internal")
graph = Graph()

graph.parse(base / "ontology/campus-pulse.ttl")
graph.parse(base / "ontology/seed-events.ttl")

source = (base / "sparql/queries.go").read_text(encoding="utf-8")
prefixes = re.search(r"const Prefixes = `([^`]+)`", source).group(1)

BASE = "https://campus-pulse.ufp.pt/events/"

def execute_query(name, parameter):
    pattern = rf"func {name}\([^)]*\).*?fmt\.Sprintf\(`([^`]+)`"
    template = re.search(pattern, source, re.S).group(1)
    query = prefixes + template.replace("%s", parameter)
    return list(graph.query(query))

cases = [
    ("evt-sparql", {"evt-rdf-lab"}),
    ("evt-rdf-lab", {"evt-sparql"}),
    ("evt-hackathon", set()),
    ("evt-vc-talk", set()),
    ("unknown-event", set()),
]

failures = 0

print("CQ2 - Events sharing the same category")

for event_id, expected in cases:
    rows = execute_query("EventsBySameCategory", BASE + event_id)
    actual = {str(row.event).split("/")[-1] for row in rows}
    passed = actual == expected

    print(f"\n[{'OK' if passed else 'MISS'}] {event_id}")
    print(f"Expected: {expected}")
    print(f"Actual:   {actual}")

    for row in rows:
        print(f"Suggestion: {row.title} | Category: {row.category}")

    failures += not passed


print("\nCQ3 - Events sharing common topics")

topic_cases = [
    ("evt-sparql", {
        ("evt-hackathon", "Linked Data")
    }),
    ("evt-hackathon", {
        ("evt-sparql", "Linked Data"),
        ("evt-rdf-lab", "Knowledge Graphs")
    }),
    ("evt-rdf-lab", {
        ("evt-hackathon", "Knowledge Graphs")
    }),
    ("evt-vc-talk", set()),
    ("unknown-event", set()),
]

for event_id, expected in topic_cases:
    rows = execute_query("EventsBySharedTopics", BASE + event_id)

    actual = {
        (str(row.event).split("/")[-1], str(row.topicLabel))
        for row in rows
    }

    passed = actual == expected

    print(f"\n[{'OK' if passed else 'MISS'}] {event_id}")
    print(f"Expected: {expected}")
    print(f"Actual:   {actual}")

    for row in rows:
        print(f"Suggestion: {row.title} | Shared topic: {row.topicLabel}")

    failures += not passed

print(f"\n{failures} failed competency checks")
raise SystemExit(1 if failures else 0)