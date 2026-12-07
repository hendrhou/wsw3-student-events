# Campus Pulse URI Strategy

## Base namespace

https://campus-pulse.ufp.pt/

## URI patterns

| Resource | URI pattern |
|---|---|
| Ontology terms | /ontology#ClassOrProperty |
| Events | /events/{eventId} |
| Participants | /users/{userId} |
| Venues | /venues/{venueSlug} |
| Topics | /ontology#TopicName |
| Event categories | /ontology#CategoryName |

## Design principles

- Use absolute HTTPS URIs.
- Preserve existing resource identifiers.
- Identify resources independently of their display labels.
- Reuse the same URI when referring to the same resource.
- Use database identifiers for events and participants.
- Use PascalCase for ontology classes and concepts.
- Use camelCase for ontology properties.

## Examples

- https://campus-pulse.ufp.pt/events/evt-sparql
- https://campus-pulse.ufp.pt/users/usr_vitor
- https://campus-pulse.ufp.pt/venues/lab-3
- https://campus-pulse.ufp.pt/ontology#Workshop
- https://campus-pulse.ufp.pt/ontology#SemanticWeb

## Current limitations

Venue identifiers are generated from normalized names.
Name collisions and venue renaming require further handling.
URI dereferencing is not currently verified.

## Topic identifier compatibility

RDF and SPARQL use canonical uppercase URI fragments.
Legacy Rdf and Sparql references are repaired by Class06Migration.

The migration runs at semantic-service startup.
It also enriches existing events with category and venue relationships
and classifies workshops without deleting existing event data.
