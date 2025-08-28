# Master-Slave Control System with MongoDB

This project demonstrates a simple **master-slave TCP system** in Go, where:  
- The **Master** listens for slave connections, stores them, and can broadcast commands.  
- The **Slave** connects to the Master, executes commands (like shutdown), and interacts with a MongoDB database to perform CRUD operations on movies.  

---

## Features
- **Master**:
  - Accepts multiple slave connections.  
  - Stores connections safely using a mutex.  
  - Allows sending a `shutdown` command to all slaves.  
  - Connects to a local MongoDB instance (`Movies.movies` collection).  

- **Slave**:
  - Connects to the Master over TCP.  
  - Listens for commands from the Master (e.g., shutdown).  
  - Connects to MongoDB (running on the Master’s IP).  
  - Supports terminal CRUD operations on movies:  
    - `GET` → fetch all movies  
    - `POST` → insert a new movie  
    - `UPDATE` → update an existing movie  
    - `DELETE` → delete a movie  

---

## Requirements
- **Go 1.18+**  
- **MongoDB** (running on the Master machine)  
- Same LAN or network connectivity between Master and Slave PCs  

---

## Setup

### 1. Clone the repository
```bash
git clone https://github.com/your-username/master-slave-system.git
cd master-slave-system
```

### 2. Run MongoDB on the Master PC
Make sure MongoDB is installed and running:
```bash
mongod
```

### 3. Configure IPs
- In **slave.go**, update:
```go
masterAddr := "192.168.1.5:9000"   // Replace with Master’s LAN IP
```
- In **MongoDB connection URI** inside `slave.go`:
```go
mongodb://192.168.1.5:27017
```

---

## Running the System

### On the Master PC
1. Start the master:
```bash
go run master.go
```
2. The master will:
   - Listen on port `9000` for slave connections.  
   - Accept commands from its terminal.  
   - Type `shutdown` in the Master terminal to broadcast shutdown to all slaves.  

---

### On the Slave PC
1. Start the slave:
```bash
go run slave.go
```
2. The slave will:
   - Connect to the Master and MongoDB.  
   - Wait for commands from the Master.  
   - Allow manual CRUD operations in its terminal:  

   Example:
   ```
   Enter operation (GET, POST, UPDATE, DELETE): POST
   Enter movie details (title, genre, rating, release date):
   Interstellar, Sci-Fi, 9.0, 2014
   ```

---

## Example Flow
1. Master is running on `192.168.1.5`.  
2. Slave connects to it.  
3. User on Slave inserts a movie into MongoDB.  
4. Master can broadcast a `shutdown` command → Slave executes system shutdown immediately.  

---

## Notes
- On **Windows**, the shutdown command works directly. For **Linux/Mac**, update in `slave.go`:
```go
cmd := exec.Command("shutdown", "-h", "now")
```
- Ensure MongoDB allows remote connections (edit `mongod.conf` if needed).  
