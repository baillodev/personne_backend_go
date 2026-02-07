package handlers

import (
	"net/http"

	"backend_go/internal/db"
	"backend_go/internal/models"

	"github.com/gin-gonic/gin"
)

func CreatePersonne(c *gin.Context) {
	var payload models.Personne

	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Payload invalide"})
		return
	}

	_, err := db.DB.Exec(
		"INSERT INTO personne (nom, prenom, age, photo) VALUES (?, ?, ?, ?)",
		payload.Nom,
		payload.Prenom,
		payload.Age,
		payload.Photo,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Erreur serveur"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Personne créée",
		"source":  "go",
	})
}

func GetPersonnes(c *gin.Context) {
	rows, err := db.DB.Query(
		"SELECT id, nom, prenom, age, photo FROM personne",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Erreur serveur"})
		return
	}
	defer rows.Close()

	personnes := []models.Personne{}

	for rows.Next() {
		var p models.Personne
		err := rows.Scan(&p.ID, &p.Nom, &p.Prenom, &p.Age, &p.Photo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": "Erreur serveur"})
			return
		}
		personnes = append(personnes, p)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   personnes,
		"source": "go",
	})
}

func UpdatePersonne(c *gin.Context) {
	var payload models.Personne
	id := c.Param("id")

	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Payload invalide"})
		return
	}

	_, err := db.DB.Exec(
		`
		UPDATE personne
		SET nom=?, prenom=?, age=?, photo=?
		WHERE id=?
		`,
		payload.Nom,
		payload.Prenom,
		payload.Age,
		payload.Photo,
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Erreur serveur"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Personne mise à jour",
		"source":  "go",
	})
}


func DeletePersonne(c *gin.Context) {
	var payload struct {
		ID int `json:"id"`
	}

	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Payload invalide"})
		return
	}

	_, err := db.DB.Exec("DELETE FROM personne WHERE id=?", payload.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Erreur serveur"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Personne supprimée",
		"source":  "go",
	})

}
