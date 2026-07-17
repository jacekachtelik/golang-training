FROM golang:1.26-bookworm

WORKDIR /go/src/app

# Kopiowanie modułów i kodu nie jest wymagane, ponieważ używamy montowanego wolumenu.
# Jeśli chcesz, możesz dodać tutaj dodatkowe zależności lub skrypty budowania.

CMD ["bash"]
