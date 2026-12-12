FROM alpine:latest

RUN mkdir /app

COPY ./dist/userdata-service /app

CMD [ "/app/userdata-service"]
