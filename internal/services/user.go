package services

import (
	"database/sql"
	"log/slog"
)

type UsersService struct {
	DB     *sql.DB
	Logger *slog.Logger
}

// NewUsersService will return an instance of the User Service
func NewUsersService(db *sql.DB, logger *slog.Logger) *UsersService {
	return &UsersService{
		DB:     db,
		Logger: logger.With("service", "users"),
	}
}

// CreateUser Create a new user in the database
//
// # If a user is created successfully, then the InsertedID will be set in the passed user
//
// # Validate username allows only alphanumeric characters and underscores
//
// Will return an error if the user already exists or other issues happen
func (u UsersService) CreateUser() error {
	u.Logger.Info("Creating a new user", "user", "USERNAME")

	// if user.Username == "" {
	// 	return fmt.Errorf("username cannot be empty")
	// }
	//
	// // Validate username allows only alphanumeric characters and underscores
	// if !models.ValidateUsername(user.Username) {
	// 	return fmt.Errorf("username must only contain alphanumeric characters and underscores")
	// }
	//
	// userCollection := u.DB.Collections.UsersCollection
	//
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()
	//
	// result := userCollection.FindOne(ctx, bson.D{{Key: "username", Value: user.Username}})
	//
	// if result.Err() != mongo.ErrNoDocuments {
	// 	return fmt.Errorf("user exists")
	// }
	//
	// // Set a new ObjectID for the user's _id field
	// user.ID = primitive.NewObjectID()
	// user.Password = digest.SHA256(user.Password)
	//
	// insertResult, err := userCollection.InsertOne(ctx, user)
	// if err != nil {
	// 	return fmt.Errorf("error while inserting record: %s, error was %w", user.Username, err)
	// }
	//
	// id, ok := insertResult.InsertedID.(primitive.ObjectID)
	// if !ok {
	// 	return fmt.Errorf("error while type casting InsertedID")
	// }
	//
	// user.ID = id
	//
	// slog.Info("User Created", "ID", user.ID)

	return nil
}

// DeleteUser deletes the user given the ID.
// If the user doesn't exist, does nothing.
func (u UsersService) DeleteUser(id string) error {
	u.Logger.Info("Deleting user", "id", id)
	// userCollection := u.DB.Collections.UsersCollection
	//
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()
	//
	// objectId, err := primitive.ObjectIDFromHex(id)
	// if err != nil {
	// 	return err
	// }
	//
	// userCollection.DeleteOne(ctx, bson.D{{Key: "_id", Value: objectId}})

	return nil
}

// GetUser will return the user, given an ID.
// If the user does not exist, then an error will be returned.
func (u UsersService) GetUser(id string) (any, error) {
	return nil, nil
	// userCollection := u.DB.Collections.UsersCollection
	//
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()
	//
	// user := &models.User{}
	// objectId, err := primitive.ObjectIDFromHex(id)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// err = userCollection.FindOne(ctx, bson.D{{Key: "_id", Value: objectId}}).Decode(user)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// return user, err
}

// GetUserByName will retrieve a user object given the username. Usernames should be unique
func (u UsersService) GetUserByName(username string) (any, error) {
	return nil, nil
	// userCollection := u.DB.Collections.UsersCollection
	//
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()
	//
	// user := &models.User{}
	//
	// err := userCollection.FindOne(ctx, bson.D{{Key: "username", Value: username}}).Decode(user)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// return user, err
}
