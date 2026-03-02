FROM golang:alpine AS build-stage
 
WORKDIR /app
 
# Effectively tracks changes within your go.mod file
COPY . .
 
RUN go mod tidy
ENV GOCACHE=/root/.cache/go-build
RUN cd cmd/api && go build -o /myapp

# Deploy the application binary into a lean image

FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /myapp /myapp
 
EXPOSE 3000

ENTRYPOINT [ "/myapp" ]