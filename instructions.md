# Instructions

## Register a new user:
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"Password123!"}'

## Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Password123!"}' \
  -c cookies.txt

## Logout
curl -X POST http://localhost:8080/api/auth/logout \
  -b cookies.txt

## Get All Categories
curl -X GET http://localhost:8080/api/categories \
  -b cookies.txt

## Create a new post
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -d '{"category_names":["Golang"],"content":"My first ever post"}' \
  -b cookies.txt

#### Or if you want to associate a post to more than one category:

curl -X POST http://localhost:8080/api/posts/create \
  -H "Content-Type: application/json" \
  -d '{"category_names": ["Golang", "Programming"], "content": "This is my post about Go programming"}' \
  -b cookies.txt

## Get All Posts
curl -X GET http://localhost:8080/api/posts/all \
  -b cookies.txt

## Get Post by ID
curl -X GET http://localhost:8080/api/posts/{post_id} \ 
  -b cookies.txt

## Get Post by Category
curl -X GET http://localhost:8080/api/categories/{category_id}/posts \
  -b cookies.txt

## Create a Comment on a Post
curl -X POST http://localhost:8080/api/posts/{post_id}/comment \
  -H "Content-Type: application/json" \
  -d '{"content":"This is my comment"}' \
  -b cookies.txt