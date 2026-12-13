import re
from pathlib import Path
from rdflib import Graph, Namespace, Literal
from rdflib.namespace import XSD

base = Path("services/semantic-service/internal")

graph = Graph()
graph.parse(base / "ontology/campus-pulse.ttl")
graph.parse(base / "ontology/seed-events.ttl")

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENT = Namespace("https://campus-pulse.ufp.pt/events/")
USER = Namespace("https://campus-pulse.ufp.pt/users/")

source = (base / "sparql/queries.go").read_text(encoding="utf-8")

prefixes = re.search(
    r"const Prefixes = `([^`]+)`", source
).group(1)

template = re.search(
    r"func RecommendationsFromAttendance\([^)]*\).*?fmt\.Sprintf\(`([^`]+)`",
    source, re.S
).group(1)

def execute(user, today):
    query = prefixes + (template % (str(user), today))
    return {
        (str(row.event).split("/")[-1], str(row.reason))
        for row in graph.query(query)
    }

# Simulated attendance, only in memory.
graph.add((USER.usr_vitor, CP.attended, EVENT["evt-sparql"]))

cases = [
    (
        "Same category and shared topic",
        USER.usr_vitor,
        "2026-11-01",
        {
            ("evt-rdf-lab", "Same category"),
            ("evt-hackathon", "Linked Data"),
        }
    ),
    (
        "Exclude past events",
        USER.usr_vitor,
        "2026-11-08",
        {("evt-rdf-lab", "Same category")}
    ),
    (
        "Include events happening today",
        USER.usr_vitor,
        "2026-11-26",
        {("evt-rdf-lab", "Same category")}
    ),
    (
        "No upcoming events",
        USER.usr_vitor,
        "2026-12-12",
        set()
    ),
    (
        "Student without attendance",
        USER.usr_unknown,
        "2026-11-01",
        set()
    ),
]

failures = 0

def check(name, actual, expected):
    global failures
    passed = actual == expected
    print(f"\n[{'OK' if passed else 'MISS'}] {name}")
    print(f"Expected: {expected}")
    print(f"Actual:   {actual}")
    failures += not passed

for name, user, today, expected in cases:
    check(name, execute(user, today), expected)

graph.add((USER.usr_vitor, CP.attended, EVENT["evt-rdf-lab"]))

check(
    "Exclude already attended events",
    execute(USER.usr_vitor, "2026-11-08"),
    set()
)

print(f"\n{failures} failed CQ4 checks")
raise SystemExit(1 if failures else 0)
