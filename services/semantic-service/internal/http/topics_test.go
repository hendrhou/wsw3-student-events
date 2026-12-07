package http

import "testing"

func TestTopicURIFragments(t *testing.T) {
	cases := map[string]string{
		"semantic-web":     "SemanticWeb",
		"linked-data":      "LinkedData",
		"web3":             "Web3",
		"sparql":           "SPARQL",
		"knowledge-graphs": "KnowledgeGraphs",
		"rdf":              "RDF",
	}

	for input, expected := range cases {
		if actual := pascal(input); actual != expected {
			t.Errorf("pascal(%q) = %q; expected %q",
				input, actual, expected)
		}
	}
}
