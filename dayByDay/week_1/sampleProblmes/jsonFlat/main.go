package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
)

type (
	unstructuredJSON map[string]interface{}
	flatJSON         map[string]string
)

func main() {
	filePath := flag.String("path", "./big.json", "file path")
	read, err := os.ReadFile(*filePath)
	if err != nil {
		log.Fatalf("problem reading file %s: %s", *filePath, err)
	}

	// fmt.Printf("fileName: %s\nfile::\n%s\n", *filePath, string(read))

	var jsonData unstructuredJSON
	json.Unmarshal(read, &jsonData)

	flat := flattenJSON(jsonData, "", ".")

	fmt.Println(flat)
	b, _ := json.MarshalIndent(flat, "     ", " ")
	os.WriteFile("out.json", b, 0o777)
}

func flattenJSON(jsonData map[string]interface{}, prefix, sep string) flatJSON {
	result := make(flatJSON)
	for k, v := range jsonData {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + sep + k
		}
		switch val := v.(type) {
		case map[string]interface{}:
			subResult := flattenJSON(val, fullKey, sep)
			for subK, subV := range subResult {
				result[subK] = subV
			}
		case []interface{}:
			for i, item := range val {
				itemKey := fmt.Sprintf("%s[%d]", fullKey, i)
				if itemMap, ok := item.(map[string]interface{}); ok {
					subResult := flattenJSON(itemMap, itemKey, sep)
					for subK, subV := range subResult {
						result[subK] = subV
					}
				} else {
					result[itemKey] = fmt.Sprintf("%v", item)
				}
			}
		default:
			result[fullKey] = fmt.Sprintf("%v", v)
		}
	}
	return result
}
