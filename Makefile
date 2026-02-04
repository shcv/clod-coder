PREFIX ?= $(HOME)/.local

all: game crt

game: clod-coder
crt: cool-retro-term/cool-retro-term

LDFLAGS =
ifneq ($(wildcard cool-retro-term/cool-retro-term),)
LDFLAGS += -X 'github.com/shcv/clod-coder/internal/config.DefaultCRTPath=cool-retro-term/cool-retro-term'
endif

clod-coder: $(wildcard cmd/clod-coder/*.go internal/**/*.go music/*.go) go.mod go.sum
	go build -ldflags "$(LDFLAGS)" -o $@ ./cmd/clod-coder/

release: music-check
	go build -tags bundle -ldflags "$(LDFLAGS) -s -w" -o clod-coder ./cmd/clod-coder/

music-check:
	@ls music/*.mp3 >/dev/null 2>&1 || { echo "error: no mp3 files in music/"; exit 1; }

cool-retro-term/.git:
	git submodule update --init --recursive

cool-retro-term/Makefile: cool-retro-term/.git
	cd cool-retro-term && qmake

cool-retro-term/cool-retro-term: cool-retro-term/Makefile
	$(MAKE) -C cool-retro-term

install: game
	install -d $(PREFIX)/bin
	install -m 755 clod-coder $(PREFIX)/bin/

install-crt: crt
	install -d $(PREFIX)/bin
	install -m 755 cool-retro-term/cool-retro-term $(PREFIX)/bin/

install-all: install install-crt

clean:
	rm -f clod-coder
	[ ! -f cool-retro-term/Makefile ] || $(MAKE) -C cool-retro-term clean

.PHONY: all game crt release music-check install install-crt install-all clean
