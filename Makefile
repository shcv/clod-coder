PREFIX ?= /usr/local

all: game crt

game: clod-coder clod-coder-hook
crt: cool-retro-term/cool-retro-term

LDFLAGS =
ifneq ($(wildcard cool-retro-term/cool-retro-term),)
LDFLAGS += -X 'github.com/shcv/clod-coder/internal/config.DefaultCRTPath=cool-retro-term/cool-retro-term'
endif

clod-coder: $(wildcard cmd/clod-coder/*.go internal/**/*.go) go.mod go.sum
	go build -ldflags "$(LDFLAGS)" -o $@ ./cmd/clod-coder/

clod-coder-hook: $(wildcard cmd/clod-coder-hook/*.go) go.mod go.sum
	go build -o $@ ./cmd/clod-coder-hook/

cool-retro-term/.git:
	git submodule update --init --recursive

cool-retro-term/Makefile: cool-retro-term/.git
	cd cool-retro-term && qmake

cool-retro-term/cool-retro-term: cool-retro-term/Makefile
	$(MAKE) -C cool-retro-term

install: game
	install -d $(PREFIX)/bin
	install -m 755 clod-coder $(PREFIX)/bin/
	install -m 755 clod-coder-hook $(PREFIX)/bin/

install-crt: crt
	install -d $(PREFIX)/bin
	install -m 755 cool-retro-term/cool-retro-term $(PREFIX)/bin/

install-all: install install-crt

clean:
	rm -f clod-coder clod-coder-hook
	[ ! -f cool-retro-term/Makefile ] || $(MAKE) -C cool-retro-term clean

.PHONY: all game crt install install-crt install-all clean
