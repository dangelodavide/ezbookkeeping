on run
    try
        do shell script "/bin/bash '/Users/davidedangelo/Documents/ezbookkeeping/scripts/macos/start-local.sh'"
        open location "http://127.0.0.1:8081/desktop"
    on error errorMessage
        display alert "Impossibile avviare ezBookkeeping" message errorMessage as critical
    end try
end run
