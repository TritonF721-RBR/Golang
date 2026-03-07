# ⚡ High-Concurrency Flash Sale Engine

A robust and scalable backend engine designed to handle massive traffic spikes during flash sales. Built with Golang, this system ensures absolute data integrity, preventing race conditions and over-selling even when hit by thousands of concurrent requests.

## 🎯 Architecture & Core Logic

Unlike traditional synchronous architectures that easily crash under heavy load, this engine implements an **Asynchronous Queueing System** using Go's native concurrency features:

* **Goroutines & Channels:** Incoming HTTP requests are immediately pushed to a non-blocking memory Channel, providing instant response (HTTP 202 Accepted) to the user. A dedicated pool of background workers (Goroutines) continuously processes this queue.
* **Atomic Database Updates:** Instead of relying on application-level locks (which are slow), this system leverages PostgreSQL's atomic updates (`UPDATE products SET stock = stock - 1 WHERE id = 1 AND stock > 0`) to guarantee zero over-selling.
* **Clean Architecture:** The codebase is structured for maintainability and scalability, separating concerns into `Config`, `Models`, `Repository`, `Service`, and `Controller` layers.

## 🚀 Performance Benchmark (Load Testing)

To prove the system's resilience, a custom load-testing script (`load_tester.go`) was executed to simulate an extreme flash sale scenario: **10,000 concurrent buyers fighting for 100 items.**

* **Total Requests:** 10,000 simultaneous requests.
* **Execution Time:** ~17 seconds on a local machine.
* **Result:** Exactly 100 successful purchases. The remaining 9,900 requests were gracefully rejected. **Final stock in PostgreSQL: 0 (No negative stock / leakage).**

<img width="814" height="264" alt="image" src="https://github.com/user-attachments/assets/204ab8b1-81d7-42f3-abd8-095d2f40fd35" />


<img width="604" height="261" alt="image" src="https://github.com/user-attachments/assets/ef1db005-34bf-465b-9b81-f527762851fa" />


## 🛠️ Tech Stack

* **Language:** Golang (Go)
* **Web Framework:** Gin (High-performance HTTP router)
* **ORM:** GORM
* **Database:** PostgreSQL

## ⚙️ How to Run Locally

**1. Clone the repository**
```bash
git clone [https://github.com/TritonF721-RBR/Golang.git](https://github.com/TritonF721-RBR/Golang.git)
cd Golang/flash-sale-engine
```

**2. Setup Database**
Ensure PostgreSQL is running locally. Create a database named `flashsale_db.` The system will auto-migrate the tables and seed the initial product data.

**3. Configure Environment**
Adjust the database credentials (DSN) in `config/database.go` or map it via a `.env` file to match your local PostgreSQL setup.

**4. Start the Server**
```go run main.go```

**5. Run the Load Test (Simulate Attack)**
Open a separate terminal and run the load tester to shoot 10,000 concurrent requests:
```go run load_tester.go```

Developed by TritonF721
