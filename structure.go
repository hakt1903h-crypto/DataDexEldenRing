package main

type Boss struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	Description  string `json:"description"`
	Location     string `json:"location"`
	HealthPoints string `json:"healthPoints"`
}

type NPC struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Image    string `json:"image"`
	Quote    string `json:"quote"`
	Location string `json:"location"`
	Role     string `json:"role"`
}

type Weapon struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Weight      any    `json:"weight"`
}
