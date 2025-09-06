FROM golang:alpine AS builder

WORKDIR /go/src

COPY . .

RUN go get

RUN go build -o /go/bin/backend_api

FROM alpine AS final

RUN apk update && apk add --no-cache tzdata

COPY --from=builder /go/bin/backend_api /backend_api

ENV TZ="Asia/Bangkok"

EXPOSE 6767

ENTRYPOINT [ "/backend_api" ]