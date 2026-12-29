## This is just a basic idea of what it could be like. (I realize this is just a basic understanding of API calls)

- crapi
	- (-p) --port : port number of API listens
	- (-a) --api : api name (used for output/log purposes
	- (-r) --required : desired json fields
	- (-h) --headers : desired api headers
	- (-j) --json : json response; successful response
	- (-e) --error : json response; failed response
	- (-t) --timeout : kill runtime after exceeding runtime processing request
	- (-f) --force : force json response; ignore success/failed
	- (-l) --past : pass json response from previous run 
		- used for scripts and gateway operations
	- (-b) --bin : execute binary/script execution from a successful curl call
	- (-s) --ssl : encryption version
	- (-g) --gateway : gateway mode/setting
	- (-th) --redirect-host : redirect to host on successful request; used in gateway mode
	- (-tp) --redirect-port : redirect port of host on successful request
	- --log : path to log file
	- --silent : standard output suppression; does not affect log file
	- -v : verbose level 1
	- -vv : verbose level 2
	- -vvv : verbose level 3
	- --rules : request settings, as shown above in json form, file

