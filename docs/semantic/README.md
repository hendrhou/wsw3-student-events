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

## Class 08 - OWL reasoning

### Ontology extensions

- Inverse property: hostsEvent / hostedAt.
- Transitive property: isSubTopicOf.
- Existential restriction on Event categories.
- WorkshopEvent defined through equivalentClass and hasValue.

### Deliverables

- campus-pulse-demo.owl: RDF/XML demonstration exported from Protege.
- check_reasoning.py: automated OWL RL inference tests.
- check_ontology_loading.py: simulated ontology loading test.

### Validation results

- Official Class 08 checker: 12/12 passed.
- Regression checks: 38/38 passed.
- Legacy migration checks: 10/10 passed.
- OWL reasoning checks: 5/5 passed.
- Ontology loading checks: 2/2 passed.
- Go tests and go vet: passed.
- Protege 5.6.9 with HermiT: automatic classification confirmed.

The demonstration graph intentionally omits the explicit WorkshopEvent
classification of evt-sparql. HermiT infers this classification.

### Reproduce reasoning checks

    python -m pip install rdflib owlrl
    python docs/semantic/check_reasoning.py
    python docs/semantic/check_ontology_loading.py

### Ontology loading

LoadOntology uses a SHA-256 revision marker and a conditional SPARQL
INSERT to avoid reloading an identical ontology revision.

### Remaining limitations

- Live Fuseki validation is pending because Docker is unavailable.
- Loading idempotence was simulated using RDFLib.
- Previous ontology revisions are not automatically removed.
- Runtime Fuseki queries do not have an explicitly configured OWL reasoner.


## Advanced ontology extension

### Objective

Extend Campus Pulse beyond explicit topic matching by introducing
semantic reasoning about interests, skills, prerequisites and event
difficulty.

### OWL modelling

- Property chains: hasBroaderTopic, matchesInterest,
  exposedToSkill and requiresIndirectSkill.
- Inverse property: interestOf / hasInterest.
- Transitive property: requiresPriorSkill.
- Skill hierarchy: Skill, TechnicalSkill, SoftSkill,
  SemanticWebSkill.
- Difficulty enumeration: Beginner, Intermediate, Advanced.
- Defined classes: BeginnerEvent, IntermediateEvent,
  AdvancedEvent and TechnicalLearningEvent.
- Disjoint classes, functional difficulty property,
  qualified cardinality and universal restrictions.

### Semantic services

- CQ5: direct and indirect interest recommendations.
- CQ6: skills covered by attended events.
- CQ7: direct and indirect event prerequisites.
- CQ8: automatic event classifications.

### Deliverables

- campus-pulse.ttl: extended OWL ontology.
- seed-events.ttl: demonstration metadata.
- campus-pulse-advanced-demo.owl: Protege RDF/XML demonstration.
- check_advanced_reasoning.py: positive and negative inference tests.
- check_advanced_sparql.py: tests of production SPARQL queries.
- check_advanced_constraints.py: contradiction detection tests.

### Validation results

| Validation | Passed |
| --- | ---: |
| RDF and ontology | 17/17 |
| Existing SPARQL | 5/5 |
| CQ2 and CQ3 | 10/10 |
| CQ4 attendance | 6/6 |
| Migration | 10/10 |
| Existing reasoning | 5/5 |
| Ontology loading | 2/2 |
| Advanced reasoning | 18/18 |
| Advanced SPARQL | 24/24 |
| Advanced constraints | 3/3 |
| Total | 100/100 |

Protege 5.6.9 with HermiT was used to demonstrate automatic
classification, indirect interests, skill exposure and prerequisites.

### Reproduce advanced checks

    python -m pip install rdflib owlrl
    python docs/semantic/check_advanced_reasoning.py
    python docs/semantic/check_advanced_sparql.py
    python docs/semantic/check_advanced_constraints.py

### Runtime reasoning strategy

OWL reasoning is demonstrated offline using HermiT and OWL RL.
Runtime SPARQL queries use property paths and explicit graph
patterns without requiring a configured Fuseki OWL reasoner.

### Current limitations

- Attendance indicates exposure to skills, not skill mastery.
- An undeclared skill does not prove that a student lacks it.
- OWL follows the open-world assumption; missing values are
  not necessarily inconsistencies.
- Skill and difficulty metadata are currently demonstrated
  through seed data rather than full event metadata ingestion.
- Existing Fuseki datasets may not receive updated seed metadata.
- CQ6, CQ7 and CQ8 have backend endpoints but no dedicated
  frontend integration yet.
- Live integration tests for this extension remain pending.
- Blockchain ticket validation is outside this extension's scope.
