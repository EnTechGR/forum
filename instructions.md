# Instructions

## Authentication

### Register a new user:
```
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"Password123!"}' | jq
```

### Login:
```
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Password123!"}' \
  -c cookies.txt | jq
```

### Logout:
```
curl -X POST http://localhost:8080/api/auth/logout \
  -b cookies.txt | jq
```
-------------------------------------------------------------------------------------------------------

### Get All Posts:
```
curl -X GET http://localhost:8080/api/posts | jq
```

### Get Post by ID:
```
curl -X GET http://localhost:8080/api/posts/get/61dac2c7-cd83-4c3e-ac58-e4d5198c0d35| jq
```
---------------------------------------------------------------------------------------------------------------
### Create a New Post:
```
  curl -X POST http://localhost:8080/api/posts/create/ \
    -H "Content-Type: application/json" \
    -d '{"category_id":"930578f3-f6f9-4f1d-8518-1863448e02d7","content":"This is my post content v2"}' \
    -b cookies.txt | jq
```

### Update a Post:
```
curl -X PUT http://localhost:8080/api/posts/crud/{post_id} \
  -H "Content-Type: application/json" \
  -d '{"content":"Updated post content"}' \
  -b cookies.txt | jq
```

### Delete a Post:
```
curl -X DELETE http://localhost:8080/api/posts/crud/{post_id} \
  -b cookies.txt | jq
```

----------------------------------------------------------------------------------------------------------------------------

### Get Posts from a Category:
```
curl -X GET http://localhost:8080/api/categories/930578f3-f6f9-4f1d-8518-1863448e02d7/posts | jq
```


### Get Current User's Posts:
```
curl -X GET http://localhost:8080/api/users/me/posts \
  -b cookies.txt | jq
```

### Get Current User's Liked Posts:
```
curl -X GET http://localhost:8080/api/users/me/liked \
  -b cookies.txt | jq
```

## Home Page:

curl -X GET http://localhost:8080/ \
  -b cookies.txt | jq

