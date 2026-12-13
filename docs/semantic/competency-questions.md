# Semantic Competency Questions

## 1. Objective

Campus Pulse uses its RDF knowledge graph and SPARQL queries
to provide explainable event recommendations.

Four competency questions guide the semantic recommendation system.

## 2. Competency questions

### CQ1 - Personal interests

**Question:** Which events match a student's interests?

- RDF properties: cp:hasInterest, cp:hasTopic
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
- Recommendations use explicit semantic relations, not OWL inference.
