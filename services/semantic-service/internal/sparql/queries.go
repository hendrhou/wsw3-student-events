package sparql

import (
	"fmt"
	"strings"
)

// The semantic-service SPARQL query catalogue (R8: ≥5 queries answering domain
// questions). Every query is a plain string constant — reviewable, explainable
// in the defence, and covered by tests through a fake client.

const Prefixes = `
PREFIX cp: <https://campus-pulse.ufp.pt/ontology#>
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#>
PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
`

// Q1: "Which events match this student's interests?" — the recommendation driver.
func RecommendationsForUser(userURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?event ?title ?topicLabel WHERE {
  <%s> cp:hasInterest ?interest .
  ?event a cp:Event ;
         cp:hasTopic/cp:isSubTopicOf* ?interest ;
         cp:eventTitle ?title .
  ?interest cp:topicLabel ?topicLabel .
} ORDER BY ?title
`, userURI)
}

// Q2: "Which interest concepts match a search string?" (ontology combobox).
func SearchInterests(q string) string {
	escaped := strings.ToLower(strings.ReplaceAll(q, `"`, `\"`))
	return Prefixes + fmt.Sprintf(`
SELECT ?topic ?label WHERE {
  ?topic a cp:Topic ; cp:topicLabel ?label .
  FILTER(CONTAINS(LCASE(?label), "%s"))
} ORDER BY ?label`, escaped)
}

// Q3: "Which events cover a given topic?" (related events / explainability).
func EventsByTopic(topicURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT ?event ?title WHERE {
  ?event a cp:Event ; cp:hasTopic <%s> ; cp:eventTitle ?title .
} ORDER BY ?title`, topicURI)
}

// Q4: "What topics does an event cover?" (drives the 'Why this?' explanation).
func TopicsForEvent(eventURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT ?topic ?label WHERE {
  <%s> cp:hasTopic ?topic . ?topic cp:topicLabel ?label .
} ORDER BY ?label`, eventURI)
}

// Q5: "What are this student's interest labels?" (profile explanations).
func UserInterestLabels(userURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT ?label WHERE {
  <%s> cp:hasInterest ?t . ?t cp:topicLabel ?label .
} ORDER BY ?label`, userURI)
}

// CQ2: Which other events belong to the same category?
func EventsBySameCategory(eventURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?event ?title ?category WHERE {
  <%s> cp:hasCategory ?category .
  ?event a cp:Event ;
         cp:hasCategory ?category ;
         cp:eventTitle ?title .
  FILTER(?event != <%s>)
} ORDER BY ?title`, eventURI, eventURI)
}

// CQ3: Which other events share topics with a selected event?
func EventsBySharedTopics(eventURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?event ?title ?topic ?topicLabel WHERE {
  <%s> cp:hasTopic ?topic .
  ?event a cp:Event ;
         cp:hasTopic ?topic ;
         cp:eventTitle ?title .
  ?topic cp:topicLabel ?topicLabel .
  FILTER(?event != <%s>)
} ORDER BY ?title ?topicLabel`, eventURI, eventURI)
}

// CQ4: Which upcoming events are similar to previously attended events?
func RecommendationsFromAttendance(userURI, today string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?event ?title ?previous ?previousTitle ?reason WHERE {
    VALUES ?student { <%s> }

    ?student cp:attended ?previous .

    ?previous cp:eventTitle ?previousTitle .

    ?event a cp:Event ;
           cp:eventTitle ?title ;
           cp:eventDate ?date .

    {
        ?previous cp:hasCategory ?category .
        ?event cp:hasCategory ?category .
        BIND("Same category" AS ?reason)
    }
    UNION
    {
        ?previous cp:hasTopic ?topic .
        ?event cp:hasTopic ?topic .
        ?topic cp:topicLabel ?reason .
    }

    FILTER(?date >= "%s"^^xsd:date)
    FILTER NOT EXISTS {
        ?student cp:attended ?event .
    }
}
ORDER BY ?title ?previousTitle ?reason`, userURI, today)
}

// CQ6: Which skills has a participant been exposed to through attendance?
func SkillsFromAttendance(userURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?skill ?skillLabel ?event ?title WHERE {
    <%s> cp:attended ?event .
    ?event cp:teachesSkill ?skill ;
           cp:eventTitle ?title .
    ?skill rdfs:label ?skillLabel .
    FILTER(LANGMATCHES(LANG(?skillLabel), "en"))
}
ORDER BY ?skillLabel ?title`, userURI)
}

// CQ7: Retrieve direct and indirect prerequisites for an event.
func EventPrerequisites(eventURI, userURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?skill ?skillLabel ?direct ?known WHERE {
    VALUES ?event { <%s> }
    VALUES ?student { <%s> }

    ?event cp:requiresSkill/cp:requiresPriorSkill* ?skill .
    ?skill rdfs:label ?skillLabel .

    FILTER(LANGMATCHES(LANG(?skillLabel), "en"))

    BIND(EXISTS {
        ?event cp:requiresSkill ?skill .
    } AS ?direct)

    BIND(EXISTS {
        ?student cp:hasSkill ?skill .
    } AS ?known)
}
ORDER BY DESC(?direct) ?skillLabel`, eventURI, userURI)
}

// CQ8: Classify events using their difficulty and learning objectives.
func EventClassifications(eventURI string) string {
	return Prefixes + fmt.Sprintf(`
SELECT DISTINCT ?classification ?label WHERE {
    VALUES ?event { <%s> }
    ?event a cp:Event .

    {
        VALUES (?level ?classification) {
            (cp:Beginner cp:BeginnerEvent)
            (cp:Intermediate cp:IntermediateEvent)
            (cp:Advanced cp:AdvancedEvent)
        }

        ?event cp:hasDifficulty ?level .
    }
    UNION
    {
        ?event cp:teachesSkill ?skill .
        ?skill a/rdfs:subClassOf* cp:TechnicalSkill .

        BIND(cp:TechnicalLearningEvent AS ?classification)
    }

    ?classification rdfs:label ?label .
    FILTER(LANGMATCHES(LANG(?label), "en"))
}
ORDER BY ?label`, eventURI)
}
