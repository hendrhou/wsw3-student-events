# Semantic Competency Questions

## 1. Objective

Campus Pulse uses its RDF knowledge graph and SPARQL queries
to provide explainable event recommendations.

Eight competency questions guide the semantic recommendation system.

## 2. Competency questions

### CQ1 - Personal interests

**Question:** Which events match a student's interests?

- RDF properties: cp:hasInterest, cp:hasTopic, cp:isSubTopicOf
- SPARQL function: RecommendationsForUser
- Endpoint: GET /api/recommendations/me
- Interface: Recommended for you

Example: A student interested in Semantic Web receives
Intro to SPARQL Workshop as a recommendation.

Recommendations are deduplicated and limited to five events.

### CQ2 - Same category

**Question:** Which events belong to the same category
as a selected event?

- RDF property: cp:hasCategory
- SPARQL function: EventsBySameCategory
- Endpoint: GET /api/recommendations/events/:id/category
- Interface: Events in the same category

Example: Intro to SPARQL Workshop recommends
RDF Knowledge Graphs Lab because both are workshops.

The selected event is excluded from its own recommendations.

### CQ3 - Shared topics

**Question:** Which events share common topics
with a selected event?

- RDF property: cp:hasTopic
- SPARQL function: EventsBySharedTopics
- Endpoint: GET /api/recommendations/events/:id/topics
- Interface: Events with shared topics

Example: Intro to SPARQL Workshop recommends
UFP Hackathon 2026 because both share the Linked Data topic.

Multiple matching topics are combined into one recommendation.

### CQ4 - Attendance-based recommendations

**Question:** Which upcoming events are similar to
events a student has already attended?

- RDF properties: cp:attended, cp:hasCategory, cp:hasTopic
- SPARQL function: RecommendationsFromAttendance
- Endpoint: GET /api/recommendations/me/attendance
- Interface: Based on your attendance

The cp:attended object property links a Participant to an Event.

Attendance is established through a verified check-in,
not through registration alone.

The query uses UNION to find events sharing either
a category or a semantic topic with attended events.

Past events and previously attended events are excluded.
Events happening today are included.

### CQ5 - Indirect interest recommendations

**Question:** Which events match a student's interests
through direct topics or their subtopics?

- RDF properties: cp:hasTopic, cp:isSubTopicOf,
  cp:hasInterest, cp:hasBroaderTopic, cp:matchesInterest
- SPARQL function: RecommendationsForUser
- Endpoint: GET /api/recommendations/me
- Interface: Recommended for you

Example: A student interested in Semantic Web receives
UFP Hackathon 2026 because Linked Data is a subtopic
of Semantic Web.

The runtime query uses cp:hasTopic/cp:isSubTopicOf*.
OWL property chains provide equivalent interest matching
for the demonstrated inference scenarios.

### CQ6 - Skills covered by attendance

**Question:** Which skills were covered by events
a student has attended?

- RDF properties: cp:attended, cp:teachesSkill,
  cp:exposedToSkill
- SPARQL function: SkillsFromAttendance
- Endpoint: GET /api/recommendations/me/skills
- Interface: backend only

Example: Attending Intro to SPARQL Workshop exposes
the student to SPARQL querying.

Attendance does not establish skill mastery.

### CQ7 - Event prerequisites

**Question:** Which direct and indirect skills are required
for an event, and which are already declared by the student?

- RDF properties: cp:requiresSkill, cp:requiresPriorSkill,
  cp:requiresIndirectSkill, cp:hasSkill
- SPARQL function: EventPrerequisites
- Endpoint: GET /api/recommendations/events/:id/prerequisites
- Interface: backend only

Example: An event requiring Ontology Design indirectly
requires SPARQL querying and RDF modelling.

The query distinguishes direct prerequisites from indirect
prerequisites and reports whether each skill is declared.

A false known value means that the skill is not declared,
not necessarily that the student lacks it.

### CQ8 - Automatic event classifications

**Question:** Which semantic classes describe an event
according to its difficulty and the skills it teaches?

- RDF properties: cp:hasDifficulty, cp:teachesSkill
- OWL classes: BeginnerEvent, IntermediateEvent,
  AdvancedEvent, TechnicalLearningEvent
- SPARQL function: EventClassifications
- Endpoint: GET /api/recommendations/events/:id/classifications
- Interface: backend only

Example: Intro to SPARQL Workshop is classified as both
IntermediateEvent and TechnicalLearningEvent.

The runtime query reproduces these classification patterns
using explicit metadata and subclass paths.

## 3. Architecture

1. Event-service publishes event metadata to semantic-service.
2. User-service publishes student interests.
3. Registration-service confirms attendance through check-in.
4. Semantic-service stores semantic relations in Fuseki.
5. SPARQL queries identify relevant events.
6. Semantic-service retrieves event details from event-service.
7. Kong exposes the authenticated recommendation endpoints.
8. Events MFE displays recommendations and explanations.

Attendance is pushed after check-in and synchronized from
registration-service when attendance recommendations are requested.

## 4. Explainability

Each recommendation contains:

- event: event catalogue data
- matchReason: matching category, interest or topic
- explanation: human-readable justification

The React RecommendationCard exposes the explanation
through its "Why this?" interaction.

Empty recommendation sections are hidden.

## 5. Validation

Local validation completed:

- RDF and ontology checks: 17/17
- Existing SPARQL checks: 5/5
- CQ2 and CQ3 checks: 10/10
- CQ4 checks: 6/6
- Targeted React tests: 21/21
- Semantic-service Go tests: passed
- Registration-service Go tests: passed
- TypeScript checks: passed
- Go vet: passed
- ESLint: passed

The live contract suite contains 21 tests, including
five additional competency-question scenarios.

## 6. Reproduction

From the repository root:

    python docs/semantic/check.py
    python docs/semantic/check_sparql.py
    python docs/semantic/check_competency.py
    python docs/semantic/check_attendance.py

From the services directory:

    go test ./semantic-service/... ./registration-service/... -count=1

## 7. Limitations

- CQ2 and CQ3 do not restrict recommendations to upcoming events.
- CQ4 uses calendar dates rather than event start times.
- Attendance synchronization is additive.
- Frontend unit tests use simulated API responses.
- Historical seed dates require controlled dates for CQ4 tests.
- Live Kong and Fuseki integration validation is pending CI.
- Local Docker rebuilds were deferred due to limited disk space.
- Runtime recommendations use explicit graph relations and SPARQL property paths. OWL reasoning is demonstrated offline.


## 8. Advanced ontology validation

- Advanced OWL reasoning: 18/18
- Advanced SPARQL checks: 24/24
- OWL constraint checks: 3/3
- Total permanent Python checks: 100/100

Run from the repository root:

    python docs/semantic/check_advanced_reasoning.py
    python docs/semantic/check_advanced_sparql.py
    python docs/semantic/check_advanced_constraints.py

CQ6, CQ7 and CQ8 are implemented at backend level.
Their dedicated frontend integration and live metadata
ingestion remain future work.

The advanced extension uses demonstration metadata and
synthetic test data. Live Fuseki integration remains pending.
