from pathlib import Path
from rdflib import Graph, Namespace, RDF
from owlrl import DeductiveClosure, OWLRL_Semantics

root = Path(__file__).resolve().parents[2]
folder = root / "services/semantic-service/internal/ontology"

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENTS = Namespace("https://campus-pulse.ufp.pt/events/")

g = Graph()
g.parse(folder / "campus-pulse.ttl")
g.parse(folder / "seed-events.ttl")

event = EVENTS["evt-sparql"]
venue = g.value(event, CP.hostedAt)

assert venue is not None, "Missing event venue"

inverse = (venue, CP.hostsEvent, event)
transitive = (CP.SPARQL, CP.isSubTopicOf, CP.SemanticWeb)
classification = (event, RDF.type, CP.WorkshopEvent)

# Remove the asserted classification from the test graph only.
g.remove(classification)

assert inverse not in g
assert transitive not in g
assert classification not in g

print("[OK] Expected inferred triples are not asserted")

DeductiveClosure(OWLRL_Semantics).expand(g)

assert inverse in g
print("[OK] Inverse property inference")

assert transitive in g
print("[OK] Transitive property inference")

assert classification in g
print("[OK] WorkshopEvent automatic classification")

assert (EVENTS["evt-hackathon"], RDF.type, CP.WorkshopEvent) not in g
print("[OK] No incorrect WorkshopEvent classification")

print("\nAll reasoning checks passed.")
