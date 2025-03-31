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

## Visit HomePage:

curl -X GET http://localhost:8080/ \
  -b cookies.txt

## Logout

curl -X POST http://localhost:8080/api/auth/logout \
  -b cookies.txt

## Create post

curl -X POST http://localhost:8080/api/posts \                                ──(Mon,Mar31)─┘
  -H "Content-Type: application/json" \
  -b cookies.txt \                                              
  -d '{"category_id":"3b424466-c597-4bce-9a89-f2172fccc8a6","content":"This is my first post on the forum!"}'
