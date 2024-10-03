package main

func main() {
	apiServer, err := initializeServer()
	if err != nil {
		panic(err)
	}

	panic(apiServer.Run())
}
