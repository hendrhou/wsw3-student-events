from pathlib import Path
from rdflib import Graph, Namespace, RDF
import hashlib

path = Path("services/semantic-service/internal/ontology/campus-pulse.ttl")
turtle = path.read_text(encoding="utf-8-sig")

prefixes = []
triples = []

for line in turtle.splitlines():
    trimmed = line.strip()
    if trimmed.startswith("@prefix"):
        prefixes.append("PREFIX" + trimmed[len("@prefix"):].removesuffix("."))
    elif trimmed and not trimmed.startswith(("#", "@base")):
        triples.append(line)

digest = hashlib.sha256(turtle.encode("utf-8")).hexdigest()
revision = f"<https://campus-pulse.ufp.pt/ontology/revisions/{digest}>"
marker = revision + " a <https://campus-pulse.ufp.pt/ontology#LoadedRevision> ."

update = (
    "\n".join(prefixes)
    + "\nINSERT {\n" + marker + "\n"
    + "\n".join(triples)
    + "\n}\nWHERE { FILTER NOT EXISTS { " + marker + " } }"
)

g = Graph()
g.update(update)

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")

assert (CP.Event, RDF.type, CP.Event.__class__("http://www.w3.org/2002/07/owl#Class")) in g
print("[OK] First ontology load:", len(g), "triples")

before = set(g)
g.update(update)

assert set(g) == before
print("[OK] Second load creates no duplicates")

print("Ontology loading is idempotent.")
