# Use the official Golang image to build the app
FROM golang:1.25 as builder

# Set the working directory inside the container
WORKDIR /app

# Copy the Go modules manifests
COPY go.mod go.sum ./

# Download Go modules
RUN go mod download

# Copy the source code
COPY . .

# Build the Go application
RUN go build -o main ./examples

# Use Ubuntu as the runtime image
FROM ubuntu:22.04

# Set the working directory
WORKDIR /

# Install required libraries and CA certificates
RUN apt-get update && apt-get install -y libc6 ca-certificates && apt-get clean

# Copy the compiled binary from the builder stage
COPY --from=builder /app/main .

# Expose the port the app runs on
EXPOSE 8080

# Command to run the application
CMD ["./main"]