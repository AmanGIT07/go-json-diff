package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

func main() {
	originalJSON := `{
		"name": "John",
		"matrix4D": [[[[1,2,3],[4,5,6],[4,5,6]]]],
		"old_param": "value",
		"fruits": {
			"apple": 1,
			"pears": 2,
			"arr": [1,2,3]
		}
	}`

	currentJSON := `{
		"name": "John Doe",
		"matrix4D": [[[[1,2,3],[4,5,6,7]]]],
		"age": 30,
		"fruits": {
			"apple": 1,
			"beans": 2,
			"arr": [1,3,4]
		},
		"new_object": {
			"a":1,
			"b":[1,2]
		}
	}`

	differ := NewJSONDiffer()
	diffs, err := differ.Compare(originalJSON, currentJSON)
	if err != nil {
		fmt.Printf("Error generating diff: %v\n", err)
		return
	}

	fmt.Println("Generated Diff:")
	diffJSON, err := json.MarshalIndent(diffs, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting diff: %v\n", err)
		return
	}
	fmt.Println(string(diffJSON))

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("Reconstruction Test")
	fmt.Println(strings.Repeat("=", 50))

	reconstructor := NewJSONReconstructor()
	reconstructed, err := reconstructor.ReverseDiff(currentJSON, diffs)
	if err != nil {
		fmt.Printf("Error reconstructing: %v\n", err)
		return
	}

	var originalObj, reconstructedObj interface{}
	json.Unmarshal([]byte(originalJSON), &originalObj)
	json.Unmarshal([]byte(reconstructed), &reconstructedObj)

	if reflect.DeepEqual(originalObj, reconstructedObj) {
		fmt.Println("Success: Reconstruction matches original")
	} else {
		fmt.Println("Failed: Reconstruction doesn't match")
		fmt.Println("Original:")
		fmt.Println(originalJSON)
		fmt.Println("Reconstructed:")
		fmt.Println(reconstructed)
	}

	fmt.Printf("\nGenerated %d diff entries\n", len(diffs))
}