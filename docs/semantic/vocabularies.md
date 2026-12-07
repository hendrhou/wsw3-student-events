# Campus Pulse RDF Vocabularies

## Reused namespaces

| Prefix | Namespace | Purpose |
|---|---|---|
| rdf | http://www.w3.org/1999/02/22-rdf-syntax-ns# | RDF statements and resource typing |
| rdfs | http://www.w3.org/2000/01/rdf-schema# | Class hierarchy and documentation |
| owl | http://www.w3.org/2002/07/owl# | Ontology modelling |
| xsd | http://www.w3.org/2001/XMLSchema# | Literal datatypes |
| schema | https://schema.org/ | Events, people and places |
| skos | http://www.w3.org/2004/02/skos/core# | Topics and category concepts |
| cp | https://campus-pulse.ufp.pt/ontology# | Campus Pulse domain vocabulary |

## Reused terms

| Term | Usage |
|---|---|
| rdf:type | Resource classification |
| rdfs:label | Human-readable term name |
| rdfs:comment | Term description |
| rdfs:subClassOf | Class hierarchy |
| rdfs:subPropertyOf | Property hierarchy |
| rdfs:domain | Property subject class |
| rdfs:range | Property value type |
| owl:Ontology | Ontology declaration |
| owl:Class | Domain class declaration |
| owl:ObjectProperty | Relationships between resources |
| owl:DatatypeProperty | Relationships to literal values |
| owl:versionInfo | Ontology version |
| owl:sameAs | External resource identity |
| xsd:string | Text values |
| xsd:date | Event dates |
| schema:Event | General event class |
| schema:Place | General location class |
| schema:Person | General person class |
| schema:name | Resource name |
| schema:location | Event location |
| skos:Concept | Topic and category classification |
| skos:prefLabel | Preferred concept label |
| skos:definition | Concept definition |

## Campus Pulse classes

| Class | Purpose |
|---|---|
| cp:Event | Campus event |
| cp:Venue | Event location |
| cp:Organiser | Event organiser |
| cp:Participant | Event participant |
| cp:Registration | Event registration |
| cp:Topic | Interest topic |
| cp:EventCategory | Event classification concept |
| cp:WorkshopEvent | Specialisation of campus events |

## Campus Pulse properties

| Property | Purpose |
|---|---|
| cp:hasTopic | Event topic |
| cp:hasInterest | Participant interest |
| cp:hostedAt | Event venue resource |
| cp:organizedBy | Event organiser |
| cp:registeredFor | Registered event |
| cp:registeredBy | Registered participant |
| cp:hasCategory | Event category resource |
| cp:eventTitle | Event title |
| cp:eventDate | Event date |
| cp:eventCategory | Event category text |
| cp:venueName | Event venue text |
| cp:topicLabel | Topic label |
| cp:userName | Participant name |

## Design decisions

- Reuse existing standard vocabularies where applicable.
- Model categories and topics as SKOS concepts.
- Model venues as identifiable RDF resources.
- Preserve existing literal properties for API compatibility.
- Do not introduce unsupported equivalence or identity assertions.
