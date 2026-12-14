CC      ?= cc
PKG     ?= pkg-config
PKGS    := gtk4 libadwaita-1 json-glib-1.0
CFLAGS  := -std=c11 -O2 -Wall -Wextra -Wno-unused-parameter
BIN     ?= ../bin/omega-gui

SRCS := \
	src/framing.c \
	src/bridge.c \
	src/views_main.c \
	src/views_secondary.c \
	src/views_system.c \
	src/main.c

.PHONY: all test clean

all: $(BIN)

$(BIN): $(SRCS) src/framing.h src/bridge.h src/app.h
	@mkdir -p $(dir $(BIN))
	$(CC) $(CFLAGS) $(shell $(PKG) --cflags $(PKGS)) -o $(BIN) $(SRCS) $(shell $(PKG) --libs $(PKGS))

test:
	@mkdir -p build
	$(CC) $(CFLAGS) -o build/framing_test src/framing.c tests/framing_test.c
	./build/framing_test

clean:
	rm -rf build
