package main

import (
	"fmt"
	"os"
	)

func help() {
	var Name string = "crAPI"
	var Version string = "0.0.2"

	fmt.Println("Program: \""+Name+"\"")
	fmt.Println("Version: "+Version)
	fmt.Println("Purpose: to create quick, lightweight, APIs for gateways and web services")
	fmt.Println("Usage: "+Name+" <args>")
	fmt.Println("Arguments:")
	fmt.Println("(-p) --port : port number of API listens")
	fmt.Println("(-a) --api : type of API Action (POST,GET,PUT,DELETE)")
	fmt.Println("(-n) --name : api name (used for output/log purposes")
	fmt.Println("(-r) --required : desired json structure")
	fmt.Println("(-h) --headers : desired api headers")
	fmt.Println("(-j) --json : json response; successful response")
	fmt.Println("(-e) --error : json response; failed response")
	fmt.Println("(-t) --timeout : kill runtime after exceeding runtime processing request")
	fmt.Println("(-f) --force : force json response; ignore success/failed")
	fmt.Println("(-l) --past : pass json response from previous run [used for scripts and gateway operations]")
	fmt.Println("(-b) --bin : execute binary/script execution from a successful curl call")
	fmt.Println("(-s) --ssl : encryption version")
	fmt.Println("(-g) --gateway : gateway mode/setting")
	fmt.Println("(-th) --redirect-host : redirect to host on successful request; used in gateway mode")
	fmt.Println("(-tp) --redirect-port : redirect port of host on successful request")
	fmt.Println("--log : path to log file")
	fmt.Println("--silent : standard output suppression; does not affect log file")
	fmt.Println("-v : verbose level 1")
	fmt.Println("-vv : verbose level 2")
	fmt.Println("-vvv : verbose level 3")
	fmt.Println("--rules : request settings, as shown above in json form, file")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("")
	fmt.Println("Example 1: Create a static request/response")
	fmt.Println("$ "+Name+" --port 44 --api POST --name auth --headers { key: value, key: value } --error { code: 700, message: \"success\" } --json { code: 200, message: \"success\" } --required { required_key: regex_value, required_key: regex_value }")
	fmt.Println("")
	fmt.Println("Example 2: Create a non-static request/response, where values are passed to the json using crAPI reserved/created variables, where the variable starts with \"cr\" and ends with ALL_CAPS (crVARIABLE)")
	fmt.Println("$ "+Name+" --port 44 --api POST --name auth --headers { key: value, key: value, regex_key: regex_value } --error { crERROR_KEY: crERROR_CODE } --json { crSUCCESS_KEY: crSUCCESS_KEY } --required { required_key: regex_value, required_key: regex_value }")
	fmt.Println("")
	fmt.Println("Example 3: Create API rules, as shown above, inside of a json file")
	fmt.Println("$ "+Name+" --rules /path/to/rules.json")
	fmt.Println("")
	fmt.Println("Example 4: Create API rules, as shown above, inside of a yaml file")
	fmt.Println("$ "+Name+" --rules /path/to/rules.yaml")
}


//main
func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		for arg := range args {
			fmt.Println(args[arg])
		}
	} else {
		help()
	}
}
