package mathnetru

// Article represents a journal article from mathnet.ru.
type Article struct {
	Rank    int    `json:"rank"    csv:"rank"    tsv:"rank"`
	ID      string `json:"id"      csv:"id"      tsv:"id"`
	Journal string `json:"journal" csv:"journal" tsv:"journal"`
	Year    int    `json:"year"    csv:"year"    tsv:"year"`
	Volume  int    `json:"volume"  csv:"volume"  tsv:"volume"`
	Issue   int    `json:"issue"   csv:"issue"   tsv:"issue"`
	Title   string `json:"title"   csv:"title"   tsv:"title"`
	URL     string `json:"url"     csv:"url"     tsv:"url"`
}
