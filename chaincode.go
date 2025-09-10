package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-chaincode-go/shim"
	"github.com/hyperledger/fabric-protos-go/peer"
)

// SimpleChaincode implements a simple chaincode
type SimpleChaincode struct{}

// Issue represents a civic issue
type Issue struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Init initializes the chaincode
func (t *SimpleChaincode) Init(stub shim.ChaincodeStubInterface) peer.Response {
	return shim.Success(nil)
}

// Invoke handles chaincode invocations
func (t *SimpleChaincode) Invoke(stub shim.ChaincodeStubInterface) peer.Response {
	function, args := stub.GetFunctionAndParameters()

	switch function {
	case "createIssue":
		return t.createIssue(stub, args)
	case "getIssue":
		return t.getIssue(stub, args)
	default:
		return shim.Error("Invalid function name. Available functions: createIssue, getIssue")
	}
}

// createIssue creates a new issue
func (t *SimpleChaincode) createIssue(stub shim.ChaincodeStubInterface, args []string) peer.Response {
	if len(args) != 3 {
		return shim.Error("Incorrect number of arguments. Expecting 3 (id, title, description)")
	}

	issue := Issue{
		ID:          args[0],
		Title:       args[1],
		Description: args[2],
	}

	issueJSON, err := json.Marshal(issue)
	if err != nil {
		return shim.Error(fmt.Sprintf("Error marshaling issue: %s", err.Error()))
	}

	err = stub.PutState(issue.ID, issueJSON)
	if err != nil {
		return shim.Error(fmt.Sprintf("Error saving issue: %s", err.Error()))
	}

	return shim.Success(nil)
}

// getIssue retrieves an issue by ID
func (t *SimpleChaincode) getIssue(stub shim.ChaincodeStubInterface, args []string) peer.Response {
	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1 (issue ID)")
	}

	issueJSON, err := stub.GetState(args[0])
	if err != nil {
		return shim.Error(fmt.Sprintf("Error getting issue: %s", err.Error()))
	}
	if issueJSON == nil {
		return shim.Error("Issue not found")
	}

	return shim.Success(issueJSON)
}

func main() {
	err := shim.Start(new(SimpleChaincode))
	if err != nil {
		fmt.Printf("Error starting SimpleChaincode: %s", err)
	}
}
