(use-modules (guix packages)
             (guix build-system go)
             (guix gexp)
             (guix git)
             ((guix licenses) #:prefix license:))

(package
  (name "claude-coder")
  (version "0.1.0")
  (source
   (local-file "." "claude-coder-checkout"
               #:recursive? #t
               #:select? (git-predicate (current-source-directory))))
  (build-system go-build-system)
  (arguments
   (list
    #:import-path "github.com/shcv/claude-coder/cmd/claude-coder"
    #:unpack-path "github.com/shcv/claude-coder"
    #:install-source? #f
    #:phases
    #~(modify-phases %standard-phases
        (add-after 'install 'install-hook
          (lambda* (#:key outputs #:allow-other-keys)
            (let* ((out (assoc-ref outputs "out"))
                   (bin (string-append out "/bin"))
                   (src "src/github.com/shcv/claude-coder"))
              (invoke "go" "build"
                      "-o" (string-append bin "/claude-coder-hook")
                      (string-append src "/cmd/claude-coder-hook"))))))))
  (home-page "https://github.com/shcv/claude-coder")
  (synopsis "Hacking minigame that integrates with Claude Code")
  (description
   "A hackertyper-style TUI game that hooks into Claude Code tool calls
via a Unix socket or TCP, turning coding sessions into a hacking minigame.")
  (license license:gpl3+))
