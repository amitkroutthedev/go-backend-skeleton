package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var secretKey = []byte("secret-key")

type UserReg struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ImageData struct {
	ImageBase64 string `json:"imagebase64"`
	Email       string `json:"email"`
}

type ImageMetadata struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Filename    string    `json:"filename" bson:"filename"`
	URL         string    `json:"url" bson:"url"`
	Size        int64     `json:"size" bson:"size"`
	ContentType string    `json:"content_type" bson:"content_type"`
	UploadedAt  time.Time `json:"uploaded_at" bson:"uploaded_at"`
	Email       string    `json:"email" bson:"email"`
}

type Server struct {
	router *chi.Mux
	db     *mongo.Database
}

func NewServer(db *mongo.Database) *Server {
	s := &Server{
		router: chi.NewRouter(),
		db:     db,
	}
	s.routes()
	return s
}
func createToken(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"username": username,
			"exp":      time.Now().Add(time.Hour * 24).Unix(),
		})

	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func verifyToken(tokenString string) error {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return err
	}

	if !token.Valid {
		return fmt.Errorf("invalid token")
	}

	return nil
}

// handlers moved to controllers.go

func main() {
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI("mongodb://localhost:27017/imageproc"))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.TODO())

	db := client.Database("imageproc")

	server := NewServer(db)
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", server.router))
}
