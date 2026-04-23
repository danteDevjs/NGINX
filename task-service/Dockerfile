
FROM golang:1.26-alpine3.22 as build
WORKDIR /app 
COPY go.mod go.sum ./
RUN go mod download 
COPY . .
RUN go build -o task 

FROM golang:1.26-alpine3.22 as prod
WORKDIR /app 
COPY --from=build /app/task /app
EXPOSE 3001
CMD [ "./task" ]
