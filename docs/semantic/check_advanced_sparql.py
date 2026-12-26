import re
from pathlib import Path
from rdflib import Graph, Namespace, RDF, Literal

BASE = Path("services/semantic-service/internal")

CP = Namespace("https://campus-pulse.ufp.pt/ontology#")
EVENT = Namespace("https://campus-pulse.ufp.pt/events/")
USER = Namespace("https://campus-pulse.ufp.pt/users/")

graph = Graph()
graph.parse(BASE / "ontology/campus-pulse.ttl")
graph.parse(BASE / "ontology/seed-events.ttl")

source = (BASE / "sparql/queries.go").read_text(encoding="utf-8")
prefixes = re.search(r"const Prefixes = `([^`]+)`", source).group(1)

student = USER["usr_vitor"]
advanced = EVENT["test-advanced-ontology"]
failures = 0

def query(name, *parameters):
    pattern = rf"func {name}\([^)]*\).*?fmt\.Sprintf\(`([^`]+)`"
    template = re.search(pattern, source, re.S).group(1)

    for parameter in parameters:
        template = template.replace("%s", str(parameter), 1)

    return list(graph.query(prefixes + template))

def check(label, passed):
    global failures
    print(f"[{'OK' if passed else 'MISS'}] {label}")
    failures += not passed

# CQ5 - Direct and indirect interest recommendations
print("\nCQ5 - Interest recommendations")

rows = query("RecommendationsForUser", student)
events = {row[0] for row in rows}

check("Direct recommendation", EVENT["evt-vc-talk"] in events)
check("Indirect recommendation", EVENT["evt-hackathon"] in events)
check("Unrelated event excluded", EVENT["evt-rdf-lab"] not in events)
check("No duplicate rows", len(rows) == len(set(rows)))

deep = EVENT["test-deep-topic"]
graph.add((deep, RDF.type, CP.Event))
graph.add((deep, CP.hasTopic, CP.SPARQL))
graph.add((deep, CP.eventTitle, Literal("Advanced SPARQL practice")))

rows = query("RecommendationsForUser", student)
check("Multi-level topic recommendation", deep in {r[0] for r in rows})

# CQ6 - Skills covered by attended events
print("\nCQ6 - Skills from attendance")

check("No attendance returns no skills",
      not query("SkillsFromAttendance", student))

graph.add((student, CP.attended, EVENT["evt-sparql"]))
graph.add((student, CP.attended, EVENT["evt-rdf-lab"]))

rows = query("SkillsFromAttendance", student)
skills = {row[0] for row in rows}

check("SPARQL skill covered", CP.SPARQLQuerying in skills)
check("RDF skill covered", CP.RDFModelling in skills)
check("Ontology skill covered", CP.OntologyDesign in skills)
check("Unrelated skill excluded", CP.Teamwork not in skills)
check("No duplicate skill rows", len(rows) == len(set(rows)))

# CQ7 - Direct and indirect prerequisites
print("\nCQ7 - Event prerequisites")

graph.add((advanced, RDF.type, CP.Event))
graph.add((advanced, CP.requiresSkill, CP.OntologyDesign))
graph.add((student, CP.hasSkill, CP.RDFModelling))

rows = query("EventPrerequisites", advanced, student)

prerequisites = {
    row[0]: (row[2].toPython(), row[3].toPython())
    for row in rows
}

check("Direct prerequisite",
      prerequisites.get(CP.OntologyDesign) == (True, False))
check("Indirect prerequisite",
      prerequisites.get(CP.SPARQLQuerying) == (False, False))
check("Multi-level and declared skill",
      prerequisites.get(CP.RDFModelling) == (False, True))
check("Unrelated prerequisite excluded", CP.Teamwork not in prerequisites)
check("Exactly three prerequisites", len(rows) == 3)

# CQ8 - Automatic event classifications
print("\nCQ8 - Event classifications")

def classifications(event):
    return {
        row[0]
        for row in query("EventClassifications", event)
    }

beginner = classifications(EVENT["evt-rdf-lab"])
intermediate = classifications(EVENT["evt-sparql"])
expert = classifications(EVENT["evt-hackathon"])

check("Beginner event", CP.BeginnerEvent in beginner)
check("Intermediate event", CP.IntermediateEvent in intermediate)
check("Advanced event", CP.AdvancedEvent in expert)
check("Technical beginner event", CP.TechnicalLearningEvent in beginner)
check("Technical intermediate event", CP.TechnicalLearningEvent in intermediate)
check("Soft skills event is not technical",
      CP.TechnicalLearningEvent not in expert)
check("Advanced event is not beginner", CP.BeginnerEvent not in expert)
check("Event without classification metadata", not classifications(deep))

print(f"\n{failures} failed advanced SPARQL checks")
raise SystemExit(1 if failures else 0)
