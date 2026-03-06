package services

import (
	"context"
	"errors"
	"time"

	"backend/config"
	"backend/models"
	"backend/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterUser(req *models.RegisterRequest) error {

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	req.Password = hash

	now := time.Now()
	user := models.User{
		ID:        primitive.NewObjectID(),
		Username:  req.Username,
		Password:  string(req.Password),
		CreatedAt: now,
	}

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = collection.InsertOne(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func LoginUser(username string, password string) (models.AuthResponse, error) {

	var user models.User

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		return models.AuthResponse{}, errors.New("invalid username")
	}

	check := utils.CheckPassword(password, user.Password)
	if !check {
		return models.AuthResponse{}, errors.New("invalid password")
	}

	token, err := utils.GenerateToken(user.ID.Hex())
	if err != nil {
		return models.AuthResponse{}, err
	}

	resp := models.AuthResponse{
		Token: token,
		User: models.UserResponse{
			ID:        user.ID.Hex(),
			Username:  user.Username,
			CreatedAt: user.CreatedAt,
		},
	}

	return resp, nil
}

func CheckUsernameExists(username string) (bool, error) {

	collection := config.DB.Collection("users")

	filter := bson.M{"username": username}

	var user models.User
	err := collection.FindOne(context.TODO(), filter).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil // ยังไม่มี user
		}
		return false, err // error จริง
	}

	return true, nil // user มีอยู่แล้ว
}
