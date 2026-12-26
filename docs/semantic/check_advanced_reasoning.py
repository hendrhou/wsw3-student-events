from pathlib import Path
from rdflib import Graph, Namespace, RDF, URIRef
from owlrl import DeductiveClosure, OWLRL_Semantics

BASE = Path("services/semantic-service/internal/ontology")

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENT = Namespace("https://campus-pulse.ufp.pt/events/")
USER = Namespace("https://campus-pulse.ufp.pt/users/")

graph = Graph()
graph.parse(BASE / "campus-pulse.ttl")
graph.parse(BASE / "seed-events.ttl")

# Synthetic test data, never persisted to the application.
student = USER["usr_vitor"]
advanced = EVENT["test-advanced-ontology"]

graph.add((student, CP.attended, EVENT["evt-sparql"]))
graph.add((student, CP.hasSkill, CP.RDFModelling))
graph.add((advanced, RDF.type, CP.Event))
graph.add((advanced, CP.requiresSkill, CP.OntologyDesign))
graph.add((advanced, CP.hasDifficulty, CP.Advanced))

expected = {
    "Broader topic": (
        EVENT["evt-hackathon"], CP.hasBroaderTopic, CP.SemanticWeb
    ),
    "Indirect interest match": (
        EVENT["evt-hackathon"], CP.matchesInterest, student
    ),
    "Direct interest match": (
        EVENT["evt-vc-talk"], CP.matchesInterest, student
    ),
    "Skill exposure": (
        student, CP.exposedToSkill, CP.SPARQLQuerying
    ),
    "Transitive prerequisite": (
        CP.OntologyDesign, CP.requiresPriorSkill, CP.RDFModelling
    ),
    "Indirect prerequisite": (
        advanced, CP.requiresIndirectSkill, CP.SPARQLQuerying
    ),
    "Multi-level prerequisite": (
        advanced, CP.requiresIndirectSkill, CP.RDFModelling
    ),
    "Beginner classification": (
        EVENT["evt-rdf-lab"], RDF.type, CP.BeginnerEvent
    ),
    "Intermediate classification": (
        EVENT["evt-sparql"], RDF.type, CP.IntermediateEvent
    ),
    "Advanced classification": (
        EVENT["evt-hackathon"], RDF.type, CP.AdvancedEvent
    ),
    "Technical classification": (
        EVENT["evt-sparql"], RDF.type, CP.TechnicalLearningEvent
    ),
}

failures = 0

def check(label, passed):
    global failures
    print(f"[{'OK' if passed else 'MISS'}] {label}")
    failures += not passed

check(
    "Expected inferences are not explicitly asserted",
    all(triple not in graph for triple in expected.values())
)

DeductiveClosure(OWLRL_Semantics).expand(graph)

for label, triple in expected.items():
    check(label, triple in graph)

check(
    "Attendance does not imply skill mastery",
    (student, CP.hasSkill, CP.SPARQLQuerying) not in graph
)

check(
    "No unrelated skill exposure",
    (student, CP.exposedToSkill, CP.Teamwork) not in graph
)

check(
    "No unrelated prerequisite",
    (advanced, CP.requiresIndirectSkill, CP.Teamwork) not in graph
)

check(
    "No unrelated interest match",
    (EVENT["evt-rdf-lab"], CP.matchesInterest, student) not in graph
)

check(
    "No incorrect technical classification",
    (EVENT["evt-hackathon"], RDF.type, CP.TechnicalLearningEvent)
    not in graph
)

error = URIRef("http://www.daml.org/2002/03/agents/agent-ont#error")

check(
    "No OWL RL inconsistency detected",
    not any(graph.triples((None, error, None)))
)

print(f"\n{failures} failed advanced reasoning checks")
raise SystemExit(1 if failures else 0)
