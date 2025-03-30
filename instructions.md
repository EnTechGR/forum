# Instructions


# Register a new user

curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"Password123!"}' | jq



# Login

curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Password123!"}' \
  -c cookies.txt | jq


# Visit HomePage

curl -X GET http://localhost:8080/ \
  -b cookies.txt 


# Create a Post

curl -X POST http://localhost:8080/api/posts/create \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{"category_id":"380a154c-84c1-4fc8-9044-1e4e7f02edde", "content":"This is a test post created with curl!"}' | jq


# Get all Posts

curl -X GET http://localhost:8080/api/posts \
  -H "Content-Type: application/json" | jq


## Get a specific post 

curl -X GET http://localhost:8080/api/posts/41f1a9c6-542e-4036-bf19-c8bd78853410 | jq

# Logout

curl -X POST http://localhost:8080/api/auth/logout \
  -b cookies.txt | jq

