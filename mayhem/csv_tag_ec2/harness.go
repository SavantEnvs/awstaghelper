// Package csvtagec2 fuzzes the CSV file reader (pkg.ReadCsv) and the CSV-to-EC2-tag
// logic (pkg.TagEc2) with an in-memory EC2 client: no network, no credentials.
package csvtagec2

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/aws/aws-sdk-go/service/ec2/ec2iface"
	"github.com/mpostument/awstaghelper/pkg"
)

type recorder struct {
	ec2iface.EC2API
	calls []*ec2.CreateTagsInput
}

func (m *recorder) CreateTags(in *ec2.CreateTagsInput) (*ec2.CreateTagsOutput, error) {
	m.calls = append(m.calls, in)
	return &ec2.CreateTagsOutput{}, nil
}

// Fuzz writes data to a temp file, reads it back with pkg.ReadCsv and tags with TagEc2.
func Fuzz(data []byte) int {
	// pkg.ReadCsv calls log.Fatal on a malformed CSV, so reject those first with the
	// same encoding/csv reader it uses.
	if _, err := csv.NewReader(bytes.NewReader(data)).ReadAll(); err != nil {
		return -1
	}
	f, err := os.CreateTemp("", "awstaghelper-*.dat")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}

	rows := pkg.ReadCsv(f.Name())
	m := &recorder{}
	pkg.TagEc2(rows, m)

	// Oracle: one CreateTags call per data row, the id from column 0, one tag per header column.
	want := 0
	if len(rows) > 1 {
		want = len(rows) - 1
	}
	if len(m.calls) != want {
		panic(fmt.Sprintf("got %d CreateTags calls, want %d", len(m.calls), want))
	}
	for i, c := range m.calls {
		row := rows[i+1]
		if len(c.Resources) != 1 || *c.Resources[0] != row[0] {
			panic("wrong resource id")
		}
		if len(c.Tags) != len(rows[0])-1 {
			panic("wrong tag count")
		}
		for j, t := range c.Tags {
			if *t.Key != rows[0][j+1] || *t.Value != row[j+1] {
				panic("wrong tag key/value")
			}
		}
	}
	return 0
}
