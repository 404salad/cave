package main

type MinimalEvent struct {
	TimeUS int64 `json:"time_us"`
	Commit struct {
		Record struct {
			Text string `json:"text"`
		} `json:"record"`
	} `json:"commit"`
}
