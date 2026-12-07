package sparql

const Class06Migration = Prefixes + `
# Repair legacy topic identifiers.
DELETE { ?s ?p ?old }
INSERT { ?s ?p ?correct }
WHERE {
    VALUES (?old ?correct) {
        (cp:Rdf cp:RDF)
        (cp:Sparql cp:SPARQL)
    }
    VALUES ?p { cp:hasTopic cp:hasInterest }
    ?s ?p ?old .
};

# Add category relationships.
INSERT { ?event cp:hasCategory ?category }
WHERE {
    ?event a cp:Event ;
           cp:eventCategory ?label .

    VALUES (?name ?category) {
        ("workshop" cp:Workshop)
        ("talk" cp:Talk)
        ("hackathon" cp:Hackathon)
        ("fair" cp:Fair)
        ("seminar" cp:Seminar)
        ("social" cp:Social)
    }

    FILTER(LCASE(STR(?label)) = ?name)
    FILTER NOT EXISTS { ?event cp:hasCategory ?existing }
};

# Classify existing workshops.
INSERT { ?event a cp:WorkshopEvent }
WHERE {
    ?event a cp:Event ;
           cp:hasCategory cp:Workshop .
};

# Add missing venue resources and relationships.
INSERT {
    ?event cp:hostedAt ?venue .
    ?venue a cp:Venue ;
           <https://schema.org/name> ?name .
}
WHERE {
    ?event a cp:Event ;
           cp:venueName ?name .

    FILTER NOT EXISTS { ?event cp:hostedAt ?existing }

    BIND(REPLACE(LCASE(STR(?name)), "[^a-z0-9]+", "-") AS ?raw)
    BIND(REPLACE(?raw, "^-+|-+$", "") AS ?slug)

    FILTER(STRLEN(?slug) > 0)

    BIND(IRI(CONCAT(
        "https://campus-pulse.ufp.pt/venues/", ?slug
    )) AS ?venue)
}
`
