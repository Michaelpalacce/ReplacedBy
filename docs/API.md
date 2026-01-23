# API

## Users

### POST `/users`

- `curl -X POST   http://localhost:8080/users/   -H 'Content-Type: application/json'   -d '{"username":"test","password":"test","encryptionKey":"test"}' -v` 

## Counter

### GET `/counter`

```sh
curl -X GET http://localhost:8080/counter   -H 'Content-Type: application/json' -v 
```
