package main

import (
    "bufio"
    "context"
    "fmt"
    "net"
    "os"
    "sync"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

var (
    slaveConnections []net.Conn
    mutex            sync.Mutex
)

func main() {
    // Define the port to listen on
    port := "9000" // Change this to the desired port number

    // Start listening for incoming connections
    listener, err := net.Listen("tcp", ":"+port)
    if err != nil {
        fmt.Println("Error listening:", err.Error())
        os.Exit(1)
    }
    defer listener.Close()

    fmt.Println("Master is listening on port", port)

    var wg sync.WaitGroup

    // Start a goroutine to listen for input commands
    go func() {
        scanner := bufio.NewScanner(os.Stdin)
        for scanner.Scan() {
            command := scanner.Text()
            if command == "shutdown" {
                broadcastShutdown()
            } else {
                fmt.Println("Unknown command:", command)
            }
        }
    }()

    // Connect to MongoDB
    ctx := context.Background()
    client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
    if err != nil {
        fmt.Println("Error connecting to MongoDB:", err)
        os.Exit(1)
    }
    defer client.Disconnect(ctx)

    // Check if the connection to the database has been made successfully
    err = client.Ping(ctx, nil)
    if err != nil {
        fmt.Println("Failed to connect to MongoDB:", err)
    } else {
        fmt.Println("Connected to MongoDB database")
    }

    // Get a handle for your collection
    collection := client.Database("Movies").Collection("movies")

    // Accept connections of slaves
    for {
        conn, err := listener.Accept()
        if err != nil {
            fmt.Println("Error accepting connection:", err.Error())
            return
        }
        fmt.Println("Slave Connected:", conn.RemoteAddr())

        // Lock the mutex to safely access shared data
        mutex.Lock()
        slaveConnections = append(slaveConnections, conn)
        mutex.Unlock()

        // Handle connections concurrently
        wg.Add(1)
        go handleConnection(conn, collection, &wg)
    }

    // Wait for all connections to finish
    wg.Wait()
}

func handleConnection(conn net.Conn, collection *mongo.Collection, wg *sync.WaitGroup) {
    defer wg.Done()
    defer conn.Close()

    // Read commands from the slave
    scanner := bufio.NewScanner(conn)
    for scanner.Scan() {
        command := scanner.Text()
        fmt.Println(command)
    }
}

func broadcastShutdown() {
    // Lock the mutex to safely access shared data
    mutex.Lock()
    defer mutex.Unlock()

    fmt.Println("Broadcasting shutdown command to all slaves...")

    // Send shutdown command to all connected slaves
    for _, conn := range slaveConnections {
        _, err := fmt.Fprintf(conn, "shutdown\n")
        if err != nil {
            fmt.Printf("Failed to send shutdown command to %s: %v\n", conn.RemoteAddr(), err)
        }
    }

    fmt.Println("Shutdown command sent to all slaves")
}
