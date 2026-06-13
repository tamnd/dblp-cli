package dblp

// Publication is the record emitted for DBLP publication search results.
type Publication struct {
	Rank    int    `json:"rank"`
	Title   string `json:"title"`
	Authors string `json:"authors"`
	Venue   string `json:"venue"`
	Year    string `json:"year"`
	Type    string `json:"type"`
	Access  string `json:"access"`
	URL     string `json:"url"`
}

// Author is the record emitted for DBLP author search results.
type Author struct {
	Rank int    `json:"rank"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Venue is the record emitted for DBLP venue search results and the top list.
type Venue struct {
	Rank int    `json:"rank"`
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}
