FROM ubuntu:latest
LABEL authors="ellison"
COPY main /main
COPY hello.html /hello.html
EXPOSE 8080
CMD ["./main"]