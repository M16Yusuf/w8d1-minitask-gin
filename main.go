package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// dummy data untuk pura-puranya database
var Dummydata = []map[string]string{
	{"email": "yusuf@gmail.com", "password": "ganteng112233"},
	{"email": "anisa@gmail.com", "password": "cakep112233"},
}

type Body struct {
	Email    string `json:"email"`
	Password string `json:"pwd"`
}

func main() {
	route := gin.Default()

	route.POST("/login", func(ctx *gin.Context) {
		body := Body{}

		// binding dan tampilkan error jika gagal binding
		if err := ctx.ShouldBind(&body); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error":   err.Error(),
				"success": false,
			})
		}

		// Validation login
		if err := LoginValidation(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
				"login": false,
			})
		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"login": true,
			})
		}

	})

	// run the project
	route.Run()
}

// login validation
func LoginValidation(body Body) error {
	var isFound bool
	for idx := range Dummydata {
		// cek email apakah ada atau tidak
		if Dummydata[idx]["email"] == body.Email {
			if Dummydata[idx]["password"] == body.Password {
				isFound = true
				return nil
			} else {
				return errors.New("password salah")
			}
		} else {
			isFound = false
		}
	}
	// jika data tidak ditemukan
	if !isFound {
		return errors.New("email atau password salah")
	}
	return nil
}
