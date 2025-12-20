# Discount Module Assignment

**Author:** Yuttaphong Somsakul

## Description
This is a discount calculation module built with Go and the Gin framework.

## Setup
```bash
# Clone the repository
git clone https://github.com/jeedddiiii/discount-module-assignment

# Navigate to project directory
cd discount-module-assignment

# Install dependencies
go mod download

# Run the application
go run main.go
```

## API Endpoints

### Calculate Discount
**Endpoint:** `POST /discount`

#### Request Body Example
```json
{
    "products": [
        {
            "id": 1,
            "name": "T-Shirt",
            "category": "Clothing",
            "amount": 1,
            "price": 100
        },
        {
            "id": 2,
            "name": "Hat",
            "category": "Accessories",
            "amount": 1,
            "price": 250
        },
        {
            "id": 3,
            "name": "Belt",
            "category": "Accessories",
            "amount": 1,
            "price": 300
        }
    ],
    "campaigns": [
        {
            "type": "COUPON_PERCENTAGE",
            "percentage": 10
        },
        {
            "type": "ON_TOP_CATEGORY",
            "category": "Clothing",
            "percentage": 15
        },
        {
            "type": "SEASONAL",
            "every": 300,
            "discount": 40
        }
    ]
}
```

#### Response Example
```json
{
    "total_price": 530
}
```

## Testing
```bash
# Run tests
go test ./...
