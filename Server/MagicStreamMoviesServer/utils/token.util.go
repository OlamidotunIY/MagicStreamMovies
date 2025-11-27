package utils

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/OlamidotunIY/MagicStreamMovies/Server/MagicStreamMoviesServer/database"
	"github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type SignedDetails struct {
	Email     string
	FirstName string
	LastName  string
	UserId    string
	Role      string
	jwt.RegisteredClaims
}

var SECRET_KEY string = os.Getenv("SECRET_KEY")
var SECRET_REFRESH_KEY string = os.Getenv("SECRET_REFRESH_KEY")
var userCollection *mongo.Collection = database.OpenCollection("users")

func GenerateAllTokens(email string, firstName string, lastName string, userId string, role string) (signedToken string, signedRefreshToken string, err error) {
	claims := &SignedDetails{
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		UserId:    userId,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "MagicStreamMovies",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err = token.SignedString([]byte(SECRET_KEY))

	if err != nil {
		return "", "", err
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedRefreshToken, err = refreshToken.SignedString([]byte(SECRET_REFRESH_KEY))

	if err != nil {
		return "", "", err
	}

	return signedToken, signedRefreshToken, nil
}

func UpdateAllTokens(signedToken string, signedRefreshToken string, userId string) (err error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	updatedAt, _ := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

	_, err = userCollection.UpdateOne(ctx, bson.M{"user_id": userId}, bson.M{"$set": bson.M{"token": signedToken, "refresh_token": signedRefreshToken, "updated_at": updatedAt}})

	if err != nil {
		return err
	}

	return nil
}

func GetAccessToken(c *gin.Context) (string, error) {
	authHeader := c.Request.Header.Get("Authorization")

	if authHeader == "" {
		return "", errors.New("authorization header is missing")
	}

	tokenString := authHeader[len("Bearer "):]

	if tokenString == "" {
		return "", errors.New("token is missing")
	}

	return tokenString, nil
}

func ValidateToken(signedToken string) (claims *SignedDetails, err error) {
	claims = &SignedDetails{}

	token, err := jwt.ParseWithClaims(signedToken, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(SECRET_KEY), nil
	})

	if err != nil {
		return nil, err
	}

	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, errors.New("unexpected signing method")
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token has expired")
	}

	return claims, nil
}

func GetUserIdFromContext(c *gin.Context) (string, error) {
	userId, exist := c.Get("userId")
	if !exist {
		return "", errors.New("user_id not found in context")
	}

	userIdStr, ok := userId.(string)
	if !ok {
		return "", errors.New("user_id is not a string")
	}

	return userIdStr, nil
}

func GetUserRoleFromContext(c *gin.Context) (string, error) {
	role, exist := c.Get("role")
	if !exist {
		return "", errors.New("role not found in context")
	}

	roleStr, ok := role.(string)
	if !ok {
		return "", errors.New("role is not a string")
	}

	return roleStr, nil
}
