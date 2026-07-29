FROM golang:1.22-bullseye

WORKDIR /go/src/app

# Pobranie pakietu go-randomdata do cache modułów podczas budowania obrazu.
RUN mkdir -p /tmp/go-randomdata && \
    cd /tmp/go-randomdata && \
    go mod init temp && \
    go get github.com/Pallinder/go-randomdata@latest && \
    rm -rf /tmp/go-randomdata

# Kopiowanie modułów i kodu nie jest wymagane, ponieważ używamy montowanego wolumenu.
# Jeśli chcesz, możesz dodać tutaj dodatkowe zależności lub skrypty budowania.

CMD ["bash"]
