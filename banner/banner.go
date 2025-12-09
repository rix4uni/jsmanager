package banner

import (
	"fmt"
)

// prints the version message
const version = "v0.0.1"

func PrintVersion() {
	fmt.Printf("Current jsmanager version %s\n", version)
}

// Prints the Colorful banner
func PrintBanner() {
	banner := `
       _                                                         
      (_)_____ ____ ___   ____ _ ____   ____ _ ____ _ ___   _____
     / // ___// __  __ \ / __  // __ \ / __  // __  // _ \ / ___/
    / /(__  )/ / / / / // /_/ // / / // /_/ // /_/ //  __// /    
 __/ //____//_/ /_/ /_/ \__,_//_/ /_/ \__,_/ \__, / \___//_/     
/___/                                       /____/
`
	fmt.Printf("%s\n%60s\n\n", banner, "Current jsmanager version "+version)
}
