# Class 06 - Semantic Web validation

## Deliverables

- campus-pulse.ttl: domain ontology.
- seed-events.ttl: RDF demonstration graph.
- queries.go: five SPARQL queries.
- migration.go: migration of legacy RDF data.
- uri.md: URI strategy.
- vocabularies.md: reused and local vocabularies.

## Validation results

Official Class 06 checker: 14/14 passed.

- Domain graph: 63 triples.
- Domain entities: 15.
- Relations between entities: 18.
- Ontology: 138 triples.
- Classes: 8.
- Subclass relationships: 6.
- Properties: 13.
- Domain and range: 13/13.

## Reproduce local checks

Install the Python dependency:

    python -m pip install rdflib

Run from the repository root:

    python docs/semantic/check.py
    python docs/semantic/check_sparql.py
    python docs/semantic/check_migration.py

Latest results:

- RDF checks: 17/17 passed.
- SPARQL checks: 5/5 passed.
- Simulated migration checks: 10/10 passed.

## Migration

The migration runs after ontology and seed loading.
It repairs legacy topic references, adds missing category
and venue relationships, and classifies workshop events.

Idempotence was verified using RDFLib.

## Remaining limitations

- Go tests and live Fuseki validation are pending CI.
- OWL reasoner validation is not yet confirmed.
- External owl:sameAs identity requires semantic verification.
- Venue name collisions and renaming remain unsupported.
- Existing obsolete event relationships are not fully reconciled.
- Shared topic definitions appear in both Turtle files.
- Legacy ontology axioms may remain in persistent Fuseki datasets.
