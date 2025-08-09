package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

func (s *Server) registerUser(w http.ResponseWriter, r *http.Request) {
	var user UserReg
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if user.Email == "" || user.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	userCollection := s.db.Collection("users")

	// Check if email already exists
	var existingUser UserReg
	err := userCollection.FindOne(context.TODO(), map[string]interface{}{"email": user.Email}).Decode(&existingUser)
	if err == nil {
		http.Error(w, "Email has already registered", http.StatusConflict)
		return
	}
	if err != mongo.ErrNoDocuments {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	_, err = userCollection.InsertOne(context.TODO(), user)
	if err != nil {
		http.Error(w, "Failed to register user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User registered successfully"))
}

func (s *Server) loginUser(w http.ResponseWriter, r *http.Request) {
	var user UserReg
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if user.Email == "" || user.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	userCollection := s.db.Collection("users")

	existingUser := UserReg{}
	err := userCollection.FindOne(context.TODO(), map[string]interface{}{"email": user.Email}).Decode(&existingUser)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if existingUser.Password != user.Password {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	token, err := createToken(user.Email)
	if err != nil {
		http.Error(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})

}

func (s *Server) uploadImage(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form data (max 32MB)
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Get the file from form data
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "No image file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Get email from form data
	email := r.FormValue("email")
	if email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	// Create uploads directory if it doesn't exist
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "Failed to create upload directory", http.StatusInternalServerError)
		return
	}

	// Generate unique filename
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%d_%s", timestamp, header.Filename)
	filepath := filepath.Join(uploadDir, filename)

	// Create the file on disk
	dst, err := os.Create(filepath)
	if err != nil {
		http.Error(w, "Failed to create file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy the uploaded file to the destination file
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Create image metadata
	imageMetadata := ImageMetadata{
		Filename:    header.Filename,
		URL:         fmt.Sprintf("/uploads/%s", filename),
		Size:        header.Size,
		ContentType: header.Header.Get("Content-Type"),
		UploadedAt:  time.Now(),
		Email:       email,
	}

	// Save metadata to MongoDB
	imageCollection := s.db.Collection("images")
	result, err := imageCollection.InsertOne(context.TODO(), imageMetadata)
	if err != nil {
		// If MongoDB insertion fails, delete the uploaded file
		os.Remove(filepath)
		http.Error(w, "Failed to save image metadata", http.StatusInternalServerError)
		return
	}

	// Set the ID from MongoDB result
	if oid, ok := result.InsertedID.(interface{}); ok {
		imageMetadata.ID = fmt.Sprintf("%v", oid)
	}

	// Delete the uploaded file after successful MongoDB insertion
	err = os.Remove(filepath)
	if err != nil {
		log.Printf("Warning: Failed to delete uploaded file %s: %v", filepath, err)
		// Don't return error here as the main operation (MongoDB insertion) was successful
	}

	// Return the image details
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(imageMetadata)
}
