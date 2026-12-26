from pathlib import Path
from rdflib import Graph, Namespace, RDF, URIRef
from owlrl import DeductiveClosure, OWLRL_Semantics

BASE = Path("services/semantic-service/internal/ontology")

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENT = Namespace("https://campus-pulse.ufp.pt/events/")

ERROR = URIRef(
    "http://www.daml.org/2002/03/agents/agent-ont#error"
)

def detect_errors(extra_triples=()):
    graph = Graph()
    graph.parse(BASE / "campus-pulse.ttl")
    graph.parse(BASE / "seed-events.ttl")

    for triple in extra_triples:
        graph.add(triple)

    DeductiveClosure(OWLRL_Semantics).expand(graph)

    return list(graph.triples((None, ERROR, None)))

cases = [
    (
        "Valid ontology and seed data",
        (),
        False
    ),
    (
        "Conflicting difficulty levels",
        ((EVENT["evt-rdf-lab"], CP.hasDifficulty, CP.Advanced),),
        True
    ),
    (
        "Disjoint technical and soft skills",
        ((CP.Teamwork, RDF.type, CP.TechnicalSkill),),
        True
    ),
]

failures = 0

for label, triples, expected_error in cases:
    errors = detect_errors(triples)
    passed = bool(errors) == expected_error

    print(f"[{'OK' if passed else 'MISS'}] {label}")
    failures += not passed

print(f"\n{failures} failed constraint checks")
raise SystemExit(1 if failures else 0)
