import re
from pathlib import Path
from rdflib import Graph, Namespace, Literal
from rdflib.namespace import RDF

root = Path(__file__).resolve().parents[2]
base = root / "services/semantic-service/internal"

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENT = Namespace("https://campus-pulse.ufp.pt/events/")
VENUE = Namespace("https://campus-pulse.ufp.pt/venues/")
USER = Namespace("https://campus-pulse.ufp.pt/users/")
SCHEMA = Namespace("https://schema.org/")

graph = Graph()
graph.parse(base / "ontology/campus-pulse.ttl")

# Simulate legacy data.
event = EVENT["legacy-workshop"]
user = USER["legacy-user"]

graph.add((event, RDF.type, CP.Event))
graph.add((event, CP.eventTitle, Literal("Legacy Workshop")))
graph.add((event, CP.eventCategory, Literal("Workshop")))
graph.add((event, CP.venueName, Literal("Building D, Room 2.14")))
graph.add((event, CP.hasTopic, CP.Rdf))
graph.add((event, CP.hasTopic, CP.Sparql))
graph.add((user, RDF.type, CP.Participant))
graph.add((user, CP.hasInterest, CP.Rdf))

queries = (base / "sparql/queries.go").read_text(encoding="utf-8")
source = (base / "sparql/migration.go").read_text(encoding="utf-8")

prefixes = re.search(r"const Prefixes = `([^`]+)`", queries).group(1)
migration = prefixes + re.search(r"Prefixes \+ `([^`]+)`", source).group(1)

before = set(graph)
graph.update(migration)

venue = VENUE["building-d-room-2-14"]

checks = {
    "RDF topic repaired":
        (event, CP.hasTopic, CP.RDF) in graph,
    "SPARQL topic repaired":
        (event, CP.hasTopic, CP.SPARQL) in graph,
    "User interest repaired":
        (user, CP.hasInterest, CP.RDF) in graph,
    "Legacy topic references removed":
        not list(graph.triples((None, CP.hasTopic, CP.Rdf)))
        and not list(graph.triples((None, CP.hasTopic, CP.Sparql)))
        and not list(graph.triples((None, CP.hasInterest, CP.Rdf))),
    "Category relationship created":
        (event, CP.hasCategory, CP.Workshop) in graph,
    "Workshop classification":
        (event, RDF.type, CP.WorkshopEvent) in graph,
    "Venue relationship created":
        (event, CP.hostedAt, venue) in graph,
    "Venue resource created":
        (venue, RDF.type, CP.Venue) in graph
        and (venue, SCHEMA.name, Literal("Building D, Room 2.14")) in graph,
    "Existing data preserved":
        all(triple in graph for triple in before
            if triple[2] not in (CP.Rdf, CP.Sparql)),
}

# Run the migration a second time.
after_first = set(graph)
graph.update(migration)

checks["Migration is idempotent"] = set(graph) == after_first

for name, passed in checks.items():
    print(f"[{'OK' if passed else 'MISS'}] {name}")

failures = sum(not passed for passed in checks.values())

print(f"\n{failures} failed migration checks")
raise SystemExit(1 if failures else 0)
