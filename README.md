# Assignment 1 – Order Service + Payment Service

## Project Overview

This project consists of two separate Go microservices:

* **Order Service** – responsible for creating and managing orders
* **Payment Service** – responsible for processing payments and checking limits

## How It Works

When a user creates an order, the Order Service:

1. Saves the order with status **Pending**
2. Sends a request to the Payment Service
3. Gets a response:

   * **Authorized** → order becomes **Paid**
   * **Declined** → order becomes **Failed**

So basically:
**Order Service creates the order → Payment Service decides if payment is allowed → Order Service updates the result**


## How to Run the Project

1. Create two PostgreSQL databases:

* `orderdb`
* `paymentdb`

2. Start both services:

* Run **payment-service** (port 8081)
* Run **order-service** (port 8082)


## API Endpoints

### Order Service (localhost:8082)

* **POST /orders**
  Create a new order. It will automatically call the Payment Service.

* **GET /orders/{id}**
  Get order details from the database

* **PATCH /orders/{id}/cancel**
  Cancel an order (only if status is Pending)


### Payment Service (localhost:8081)

* **POST /payments**
  Process a payment and return result (**Authorized** or **Declined**)

* **GET /payments/{order_id}**
  Get payment status by order ID


## Business Rules

* Amount is stored as **int64** (no floating point numbers)
* Amount must be greater than 0
* If amount is more than 100000 → payment is **Declined**
* Orders with status **Paid** cannot be cancelled
* Order Service uses a timeout (2 seconds) when calling Payment Service
* If Payment Service is down → Order Service returns **503 error** and marks order as Failed
