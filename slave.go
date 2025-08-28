package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Define the master address
	masterAddr := "192.168.1.5:9000" // Change this to the master's IP address and port

	// Connect to the master
	conn, err := net.Dial("tcp", masterAddr)
	if err != nil {
		fmt.Println("Error connecting to master:", err)
		return
	}
	fmt.Println("Connected to master:", masterAddr)
	defer conn.Close()

	// Start a goroutine to handle incoming messages from the master
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			command := scanner.Text()
			fmt.Println("Received command from master:", command)

			// Execute commands
			if command == "shutdown" {
				fmt.Println("Shutting down...")
				cmd := exec.Command("shutdown","/s","/t","0")
				err := cmd.Run()
				if err != nil {
					fmt.Println("Error: ",err)
					return
				}
				return
			} else {
				// Handle other commands if needed
				fmt.Println("Unknown command:", command)
			}
		}
	}()

	// Connect to MongoDB
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://192.168.1.5:27017"))
	if err != nil {
		fmt.Println("Error connecting to MongoDB:", err)
		return
	}
	defer client.Disconnect(ctx)

	// Check if the connection to the database has been made successfully
	err = client.Ping(ctx, nil)
	if err != nil {
		fmt.Println("Failed to connect to MongoDB:", err)
		return
	}
	fmt.Println("Connected to MongoDB database")

	// Define a collection
	collection := client.Database("Movies").Collection("movies")

	// Read input from the terminal and perform operations
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Enter operation (GET, POST, UPDATE, DELETE): ")
		if !scanner.Scan() {
			fmt.Println("Error reading input from terminal:", scanner.Err())
			return
		}
		operation := strings.ToUpper(scanner.Text())

		switch operation {
		case "GET":
			// Retrieve and print all movies from the database
			cursor, err := collection.Find(ctx, bson.M{})
			if err != nil {
				fmt.Println("Error retrieving movies:", err)
				continue
			}
			defer cursor.Close(ctx)

			fmt.Println("Movies:")
			for cursor.Next(ctx) {
				var movie bson.M
				if err := cursor.Decode(&movie); err != nil {
					fmt.Println("Error decoding movie:", err)
					continue
				}
				fmt.Println(movie)
			}

			// Check for cursor errors
			if err := cursor.Err(); err != nil {
				fmt.Println("Cursor error:", err)
				continue
			}

		case "POST":
			fmt.Println("Enter movie details (title, genre, rating, release date):")
			if !scanner.Scan() {
				fmt.Println("Error reading input from terminal:", scanner.Err())
				continue
			}
			movieDetails := scanner.Text()
			details := strings.Split(movieDetails, ",")
			if len(details) != 4 {
				fmt.Println("Invalid input. Please provide movie details in the format: title, genre, rating, release date")
				continue
			}

			// Create a new movie document
			movie := bson.M{
				"title":       details[0],
				"genre":       details[1],
				"rating":      details[2],
				"releaseDate": details[3],
			}

			// Insert the movie document into the collection
			_, err := collection.InsertOne(ctx, movie)
			if err != nil {
				fmt.Println("Error inserting movie:", err)
				continue
			}
			fmt.Println("Movie inserted successfully")

		case "UPDATE":
			fmt.Print("Enter movie title to update: ")
			if !scanner.Scan() {
				fmt.Println("Error reading input from terminal:", scanner.Err())
				continue
			}
			title := scanner.Text()

			// Prompt for updated details
			fmt.Println("Enter updated details for movie (title, genre, rating, release date):")
			if !scanner.Scan() {
				fmt.Println("Error reading input from terminal:", scanner.Err())
				continue
			}
			updatedDetails := scanner.Text()
			details := strings.Split(updatedDetails, ",")
			if len(details) != 4 {
				fmt.Println("Invalid input. Please provide movie details in the format: title, genre, rating, release date")
				continue
			}

			// Create a filter to find the movie by title
			filter := bson.M{"title": title}

			// Create updated movie details
			update := bson.M{
				"$set": bson.M{
					"title":       details[0],
					"genre":       details[1],
					"rating":      details[2],
					"releaseDate": details[3],
				},
			}

			// Perform the update operation
			_, err := collection.UpdateOne(ctx, filter, update)
			if err != nil {
				fmt.Println("Error updating movie details:", err)
				continue
			}
			fmt.Println("Movie details updated successfully")

		case "DELETE":
			fmt.Print("Enter movie title to delete: ")
			if !scanner.Scan() {
				fmt.Println("Error reading input from terminal:", scanner.Err())
				continue
			}
			title := scanner.Text()

			// Create a filter to find the movie by title
			filter := bson.M{"title": title}

			// Delete the movie document from the collection
			result, err := collection.DeleteOne(ctx, filter)
			if err != nil {
				fmt.Println("Error deleting movie:", err)
				continue
			}
			if result.DeletedCount == 0 {
				fmt.Println("Movie not found")
			} else {
				fmt.Println("Movie deleted successfully")
			}

		default:
			fmt.Println("Invalid operation. Please choose GET, POST, UPDATE, or DELETE")
		}
	}
}
