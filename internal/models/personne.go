package models

type Personne struct {
	ID     *int     `json:"id"`
	Nom    string  `json:"nom"`
	Prenom string  `json:"prenom"`
	Age    int     `json:"age"`
	Photo  *string `json:"photo"`
}