FROM alpine:latest

RUN mkdir /app

COPY ./dist/rpc-broker /app

CMD [ "/app/rpc-broker"]
