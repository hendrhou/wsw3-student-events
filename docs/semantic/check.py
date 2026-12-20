from pathlib import Path
from rdflib import Graph, Namespace, URIRef, Literal
from rdflib.namespace import RDF, RDFS, OWL, XSD

root = Path(__file__).resolve().parents[2]
folder = root / "services/semantic-service/internal/ontology"

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
SCHEMA = Namespace("https://schema.org/")

ontology = Graph().parse(folder / "campus-pulse.ttl")
data = Graph().parse(folder / "seed-events.ttl")
graph = ontology + data

failures = []

def check(name, condition):
    print(f"[{'OK' if condition else 'MISS'}] {name}")
    if not condition:
        failures.append(name)

def documented(term):
    return all(
        any(isinstance(v, Literal) and v.language
            for v in ontology.objects(term, predicate))
        for predicate in (RDFS.label, RDFS.comment)
    )

classes = {c for c in ontology.subjects(RDF.type, OWL.Class) if isinstance(c, URIRef)}
properties = set(ontology.subjects(RDF.type, OWL.ObjectProperty))
properties |= set(ontology.subjects(RDF.type, OWL.DatatypeProperty))

entities = {s for s in data.subjects()
            if isinstance(s, URIRef)
            and str(s).startswith("https://campus-pulse.ufp.pt/")}

relations = [(s, p, o) for s, p, o in data
             if p != RDF.type and isinstance(o, URIRef)
             and str(o).startswith("https://campus-pulse.ufp.pt/")]

external = {
    ns for ns in ("https://schema.org/",
                  "http://www.w3.org/2004/02/skos/core#",
                  "http://purl.org/dc/terms/")
    if any(str(p).startswith(ns) for s, p, o in data)
}

check("Valid domain Turtle", True)
check("At least 10 entities", len(entities) >= 10)
check("At least 5 relations", len(relations) >= 5)
check("At least 2 external vocabularies", len(external) >= 2)
check("At least 3 typed literals",
      sum(isinstance(o, Literal) and o.datatype is not None
          for s, p, o in data) >= 3)
check("At least 2 language-tagged literals",
      sum(isinstance(o, Literal) and bool(o.language)
          for s, p, o in data) >= 2)
check("External owl:sameAs",
      any(isinstance(o, URIRef)
          and not str(o).startswith("https://campus-pulse.ufp.pt/")
          for o in data.objects(None, OWL.sameAs)))

check("Valid ontology Turtle", True)
headers = list(ontology.subjects(RDF.type, OWL.Ontology))
check("Documented ontology", bool(headers)
      and all(documented(t) for t in headers))
check("At least 8 classes", len(classes) >= 8)
check("At least 3 subclass relations",
      len(list(ontology.triples((None, RDFS.subClassOf, None)))) >= 3)
check("At least 5 properties", len(properties) >= 5)
check("Domain and range on all properties",
      all(ontology.value(p, RDFS.domain) is not None
          and ontology.value(p, RDFS.range) is not None
          for p in properties))
check("Documented classes and properties",
      all(documented(t) for t in classes | properties))

print("\nCampus Pulse specific checks")

events = set(data.subjects(RDF.type, CP.Event))

check("Events have valid categories", bool(events) and all(
    len(list(data.objects(e, CP.hasCategory))) == 1
    and (data.value(e, CP.hasCategory), RDF.type, CP.EventCategory) in graph
    for e in events))

check("Events have valid venues", bool(events) and all(
    len(list(data.objects(e, CP.hostedAt))) == 1
    and (data.value(e, CP.hostedAt), RDF.type, CP.Venue) in graph
    for e in events))

check("Events have valid topics", bool(events) and all(
    list(data.objects(e, CP.hasTopic))
    and all((t, RDF.type, CP.Topic) in graph
            for t in data.objects(e, CP.hasTopic))
    for e in events))

print(f"\n{len(failures)} failed checks")
raise SystemExit(1 if failures else 0)
