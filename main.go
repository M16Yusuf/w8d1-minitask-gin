package main

import (
	"errors"
	"log"
	"net/http"
	"regexp"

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

	route.POST("/register", func(ctx *gin.Context) {
		body := Body{}

		// Binding data dan tampilkan error jika gagal binding data
		if err := ctx.ShouldBind(&body); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error":       err.Error(),
				"is_register": false,
			})
		}

		// validation register
		if err := RegisterValidation(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":       err.Error(),
				"is_register": false,
			})
		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"is_register": true,
				"data":        body,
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

// register validation
func RegisterValidation(body Body) error {
	// cek format email
	// ^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$
	regexEmail := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !regexEmail.Match([]byte(body.Email)) {
		return errors.New("format penulisa email salah")
	}

	// cek jika email sudah teregistrasi
	for idx := range Dummydata {
		if Dummydata[idx]["email"] == body.Email {
			return errors.New("email sudah terdaftar")
		}
	}

	// cek format password
	// harus : huruf, angka, simbol, 8 karakter
	log.Println(body.Password)
	islengEight := len(body.Password) >= 8
	isNotHvSymbl := regexp.MustCompile(`[!@#$%^&*/><]`).MatchString(body.Password)
	isNotHvChar := regexp.MustCompile(`[a-zA-Z]`).MatchString(body.Password)
	isNotHvDigit := regexp.MustCompile(`\d`).MatchString(body.Password)

	log.Println(isNotHvSymbl, isNotHvChar, isNotHvDigit, islengEight)
	if !isNotHvChar || !isNotHvSymbl || !isNotHvDigit || !islengEight {
		return errors.New("email harus mengandung : huruf, angka, simbol, 8 karakter")
	}

	return nil
}
