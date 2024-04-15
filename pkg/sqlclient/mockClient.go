package sqlclient

import (
	"fmt"
	"os"
	"path/filepath"
)

type MockMySQLClient struct {
	innodbStatusFile string
}

func (c *MockMySQLClient) Connect() error {
	return nil
}

func (c *MockMySQLClient) getVersion() (string, error) {
	return "8.3.0", nil
}

func (c *MockMySQLClient) GetInnodbStatus() (string, error) {
	innodbStatus, err := readFileToString(c.innodbStatusFile)
	if err != nil {
		return "", err
	}
	fmt.Println("Scrapping mock file----------------------------------------------------")
	return innodbStatus, nil
}

func NewMockMySQLClient(fname string) Client {
	return &MockMySQLClient{
		innodbStatusFile: fname,
	}
}

func readFileToString(fname string) (string, error) {
	content, err := os.ReadFile(filepath.Join("testdata", fname+".txt"))
	fmt.Println("file being scrapped is :", fname)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
