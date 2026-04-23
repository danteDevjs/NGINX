
FROM golang:1.26-alpine3.22 as build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o mi-app

FROM golang:1.26-alpine3.22 as prod
LABEL title="goland-project"
LABEL description="first project in go"
WORKDIR /app 
COPY --from=build /app/mi-app /app
EXPOSE 3000
CMD [ "./mi-app" ]

