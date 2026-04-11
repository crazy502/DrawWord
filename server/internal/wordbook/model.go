package wordbook

type Entry struct {
	Word          string `json:"word"`
	Level         string `json:"level"`
	DrawableScore int    `json:"drawable_score"`
}

type TodayWordsResponse struct {
	Words []Entry `json:"words"`
}
