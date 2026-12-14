func recupererBoss() ([]Boss, error) {
	url := "https://eldenring.fanapis.com/api/bosses?limit=10"

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}