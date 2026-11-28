package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

var (
	db *sql.DB

	requestCount int
	mutex        sync.Mutex
	startTime    = time.Now()
)

type RuntimeResponse struct {
	Hostname     string `json:"hostname"`
	ServerIP     string `json:"server_ip"`
	ClientIP     string `json:"client_ip"`
	Method       string `json:"method"`
	RequestURI   string `json:"request_uri"`
	Version      string `json:"version"`
	Environment  string `json:"environment"`
	GoVersion    string `json:"go_version"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Uptime       string `json:"uptime"`
	Time         string `json:"time"`
	RequestCount int    `json:"request_count"`
}

type Server struct {
	ID          int       `json:"id"`
	Hostname    string    `json:"hostname"`
	Environment string    `json:"environment"`
	Owner       string    `json:"owner"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func getHostname() string {
	h, _ := os.Hostname()
	return h
}

func getServerIP() string {

	addrs, _ := net.InterfaceAddrs()

	for _, addr := range addrs {

		if ipnet, ok := addr.(*net.IPNet); ok {

			if !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}

		}
	}

	return "unknown"
}

func runtimeHandler(w http.ResponseWriter, r *http.Request) {

	mutex.Lock()
	requestCount++
	count := requestCount
	mutex.Unlock()

	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "1.0"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "Development"
	}

	response := RuntimeResponse{
		Hostname:     getHostname(),
		ServerIP:     getServerIP(),
		ClientIP:     r.RemoteAddr,
		Method:       r.Method,
		RequestURI:   r.RequestURI,
		Version:      version,
		Environment:  env,
		GoVersion:    runtime.Version(),
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		Uptime:       time.Since(startTime).Round(time.Second).String(),
		Time:         time.Now().Format("2006-01-02 15:04:05"),
		RequestCount: count,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func serversHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodGet:

		rows, err := db.Query(`
			SELECT id,
			       hostname,
			       environment,
			       owner,
			       status,
			       created_at
			FROM servers
			ORDER BY id
		`)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		defer rows.Close()

		var servers []Server

		for rows.Next() {

			var s Server

			err := rows.Scan(
				&s.ID,
				&s.Hostname,
				&s.Environment,
				&s.Owner,
				&s.Status,
				&s.CreatedAt,
			)

			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}

			servers = append(servers, s)

		}

		json.NewEncoder(w).Encode(servers)

	case http.MethodPost:

		var server Server

		err := json.NewDecoder(r.Body).Decode(&server)

		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		_, err = db.Exec(
			`INSERT INTO servers(hostname, environment, owner, status)
			 VALUES($1,$2,$3,$4)`,
			server.Hostname,
			server.Environment,
			server.Owner,
			server.Status,
		)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Server added successfully",
		})

	case http.MethodDelete:

		id := r.URL.Query().Get("id")

		if id == "" {

			http.Error(w, "missing id parameter", 400)
			return

		}

		_, err := db.Exec(
			`DELETE FROM servers WHERE id=$1`,
			id,
		)

		if err != nil {

			http.Error(w, err.Error(), 500)
			return

		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Server deleted successfully",
		})

	default:

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}

}

func healthHandler(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")

}

func connectDB() {

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	conn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host,
		port,
		user,
		password,
		dbname,
	)

	var err error

	db, err = sql.Open("postgres", conn)

	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to PostgreSQL successfully.")

}

func main() {

	connectDB()

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/runtime", runtimeHandler)
	http.HandleFunc("/api/servers", serversHandler)

	fmt.Println("======================================")
	fmt.Println(" Kubernetes Demo Backend")
	fmt.Println(" Listening on port 3000")
	fmt.Println("======================================")

	log.Fatal(http.ListenAndServe(":3000", nil))

}
