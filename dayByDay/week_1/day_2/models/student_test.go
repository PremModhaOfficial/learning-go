package models

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestStudent_GetFormatedResult(t *testing.T) {

	testCases := []struct {
		name string

		student Student

		expected string
	}{

		{

			name: "Formatted result for a passing student",

			student: Student{

				Name: "Bob",

				Standard: 12,

				SubjectMarsk: SubjectMarsk{

					Maths: 70,

					Physics: 60,
				},
			},

			expected: `
Student: Bob
Marks:   {
         "Math": 70,
         "Physics": 60
       }
Result:  PASSED
Marks:   65`,
		},
		{
			name: "Formatted result for a failing student",
			student: Student{
				Name:     "Charlie",
				Standard: 9,
				SubjectMarsk: SubjectMarsk{
					Maths:   20,
					Physics: 30,
				},
			},
			expected: `
Student: Charlie
Marks:   {
         "Math": 20,
         "Physics": 30
       }
Result:  FAILED
Marks:   25`,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			actual := tc.student.GetFormatedResult()

			normalizeWhitespace := func(s string) string {

				s = strings.ReplaceAll(s, "\r\n", "\n")

				s = strings.Join(strings.Fields(s), " ")

				return strings.TrimSpace(s)

			}

			normalizedActual := normalizeWhitespace(actual)

			normalizedExpected := normalizeWhitespace(tc.expected)

			if normalizedActual != normalizedExpected {

				t.Errorf("Expected formatted result:\n%s\nGot:\n%s", normalizedExpected, normalizedActual)

			}

		})

	}

}

func TestStudent_AsYAML(t *testing.T) {

	testCases := []struct {
		name string

		student Student

		expected string
	}{

		{

			name: "Student as YAML",

			student: Student{

				Name: "David",

				Standard: 10,

				SubjectMarsk: SubjectMarsk{

					Maths: 88,

					ComputerScience: 92,
				},
			},

			expected: `name: David
standard: 10
subjectmarsk:
  Computer-Science: 92
  Math: 88
`,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			actualYAML := tc.student.AsYAML()

			var actualMap, expectedMap map[string]interface{}

			err := yaml.Unmarshal([]byte(actualYAML), &actualMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal actual YAML: %v", err)

			}

			err = yaml.Unmarshal([]byte(tc.expected), &expectedMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal expected YAML: %v", err)

			}

			if !reflect.DeepEqual(actualMap, expectedMap) {

				t.Errorf("Expected YAML:\n%s\nGot:\n%s", tc.expected, actualYAML)

			}

		})

	}

}

func TestStudent_AsJSON(t *testing.T) {

	testCases := []struct {
		name string

		student Student

		expected string
	}{

		{

			name: "Student as JSON",

			student: Student{

				Name: "Eve",

				Standard: 11,

				SubjectMarsk: SubjectMarsk{

					Physics: 78,

					Maths: 85,
				},
			},

			expected: `{"Name":"Eve","Standard":11,"SubjectMarsk":{"Math":85,"Physics":78}}`,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			actualJSON := tc.student.AsJSON()

			var actualMap, expectedMap map[string]interface{}

			err := json.Unmarshal([]byte(actualJSON), &actualMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal actual JSON: %v", err)

			}

			err = json.Unmarshal([]byte(tc.expected), &expectedMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal expected JSON: %v", err)

			}

			if !reflect.DeepEqual(actualMap, expectedMap) {

				t.Errorf("Expected JSON:\n%s\nGot:\n%s", tc.expected, actualJSON)

			}

		})

	}

}

func TestStudent_GetMarksAsJSON(t *testing.T) {

	testCases := []struct {
		name string

		student Student

		expected string
	}{

		{

			name: "Marks as JSON",

			student: Student{

				SubjectMarsk: SubjectMarsk{

					Physics: 78,

					Maths: 85,
				},
			},

			expected: `{
         "Math": 85,
         "Physics": 78
       }`,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			actualJSON := tc.student.GetMarksAsJSON()

			var actualMap, expectedMap map[string]interface{}

			err := json.Unmarshal([]byte(actualJSON), &actualMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal actual Marks JSON: %v", err)

			}

			err = json.Unmarshal([]byte(tc.expected), &expectedMap)

			if err != nil {

				t.Fatalf("Failed to unmarshal expected Marks JSON: %v", err)

			}

			if !reflect.DeepEqual(actualMap, expectedMap) {

				t.Errorf("Expected Marks JSON:\n%s\nGot:\n%s", tc.expected, actualJSON)

			}

		})

	}

}

func TestNewStudent(t *testing.T) {

	testCases := []struct {
		name string

		inputName string

		inputStandard uint8

		expectedName string

		expectedStandard uint8
	}{

		{

			name: "Create a new student",

			inputName: "Alice",

			inputStandard: 10,

			expectedName: "Alice",

			expectedStandard: 10,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			student := NewStudent(tc.inputName, tc.inputStandard)

			if student.Name != tc.expectedName {

				t.Errorf("Expected name %s, got %s", tc.expectedName, student.Name)

			}

			if student.Standard != tc.expectedStandard {

				t.Errorf("Expected standard %d, got %d", tc.expectedStandard, student.Standard)

			}

			if student.SubjectMarsk == nil {

				t.Errorf("Expected SubjectMarsk to be initialized, but it is nil")

			}

			if len(student.SubjectMarsk) != 0 {

				t.Errorf("Expected SubjectMarsk to be empty, got %d subjects", len(student.SubjectMarsk))

			}

		})

	}

}

func TestStudent_AddSubjectMarks(t *testing.T) {

	testCases := []struct {
		name string

		initialMarks SubjectMarsk

		subjectToAdd Subject

		marksToAdd Marks

		expectedMarks SubjectMarsk
	}{

		{

			name: "Add new subject marks",

			initialMarks: SubjectMarsk{},

			subjectToAdd: Maths,

			marksToAdd: 85,

			expectedMarks: SubjectMarsk{Maths: 85},
		},

		{

			name: "Update existing subject marks",

			initialMarks: SubjectMarsk{Maths: 70},

			subjectToAdd: Maths,

			marksToAdd: 90,

			expectedMarks: SubjectMarsk{Maths: 90},
		},

		{

			name: "Add multiple subject marks",

			initialMarks: SubjectMarsk{Maths: 70},

			subjectToAdd: Physics,

			marksToAdd: 60,

			expectedMarks: SubjectMarsk{Maths: 70, Physics: 60},
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			student := NewStudent("Test", 10)

			student.SubjectMarsk = tc.initialMarks

			student.AddSubjectMarks(tc.subjectToAdd, tc.marksToAdd)

			if len(student.SubjectMarsk) != len(tc.expectedMarks) {

				t.Errorf("Expected %d subjects, got %d", len(tc.expectedMarks), len(student.SubjectMarsk))

			}

			for sub, expectedMark := range tc.expectedMarks {

				actualMark, ok := student.SubjectMarsk[sub]

				if !ok {

					t.Errorf("Expected subject %s to be present", sub)

				}

				if actualMark != expectedMark {

					t.Errorf("Expected marks for %s to be %d, got %d", sub, expectedMark, actualMark)

				}

			}

		})

	}

}

func TestStudent_CalculateResult(t *testing.T) {

	// Here we define the "table" of test cases

	testCases := []struct {
		name string

		student Student

		expectedResult string

		expectedAvg Marks
	}{

		{

			name: "Student Passes",

			student: Student{

				SubjectMarsk: SubjectMarsk{

					Maths: 80,

					Physics: 75,

					ComputerScience: 90,
				},
			},

			expectedResult: "PASSED",

			expectedAvg: 81,
		},

		{

			name: "Student Fails",

			student: Student{

				SubjectMarsk: SubjectMarsk{

					Maths: 20,

					Physics: 30,

					ComputerScience: 25,
				},
			},

			expectedResult: "FAILED",

			expectedAvg: 25,
		},

		{

			name: "Borderline Pass",

			student: Student{

				SubjectMarsk: SubjectMarsk{

					Maths: 35,

					Physics: 35,

					ComputerScience: 35,
				},
			},

			expectedResult: "PASSED",

			expectedAvg: 35,
		},

		{

			name: "Empty Marks",

			student: Student{

				SubjectMarsk: SubjectMarsk{},
			},

			expectedResult: "FAILED",

			expectedAvg: 0,
		},
	}

	// We loop through each test case in the table

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			// We run the function we want to test

			actualResult, actualAvg := tc.student.CalculateResult()

			// We check if the actual result matches the expected result

			if actualResult != tc.expectedResult {

				t.Errorf("Expected result %v, but got %v", tc.expectedResult, actualResult)

			}

			// We check if the actual average matches the expected average

			if actualAvg != tc.expectedAvg {

				t.Errorf("Expected average %v, but got %v", tc.expectedAvg, actualAvg)

			}

		})

	}

}
