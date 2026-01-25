# Build vue
FROM node:25.4-alpine as vuejsbuilder

WORKDIR /app
COPY . .
RUN npm i && npm run build && npm prune --production

# Build the go app
FROM golang:1.25.6 AS gobuilder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . /app
RUN rm -rf dist
COPY --from=vuejsbuilder /app/dist /app/dist

RUN CGO_ENABLED=0 GOOS=linux go build -o /server

FROM scratch
COPY --from=gobuilder /server /server
ENTRYPOINT ["/server"]
