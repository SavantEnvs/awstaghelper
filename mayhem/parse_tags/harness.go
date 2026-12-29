// Package parsetags fuzzes the export side: the comma separated --tags string and the CSV
// row building (pkg.Parse*Tags -> addHeadersToCsv/addTagsToCsv) against canned AWS listings.
package parsetags

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/autoscaling"
	"github.com/aws/aws-sdk-go/service/autoscaling/autoscalingiface"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/aws/aws-sdk-go/service/ec2/ec2iface"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/aws/aws-sdk-go/service/lambda/lambdaiface"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"
	"github.com/mpostument/awstaghelper/pkg"
)

type kv struct{ k, v string }

// state of the current input (set before every call).
var tags []kv

type ec2m struct{ ec2iface.EC2API }

func (ec2m) DescribeInstancesPages(_ *ec2.DescribeInstancesInput, f func(*ec2.DescribeInstancesOutput, bool) bool) error {
	var ts []*ec2.Tag
	for _, t := range tags {
		ts = append(ts, &ec2.Tag{Key: aws.String(t.k), Value: aws.String(t.v)})
	}
	f(&ec2.DescribeInstancesOutput{Reservations: []*ec2.Reservation{{Instances: []*ec2.Instance{{InstanceId: aws.String("i-1"), Tags: ts}}}}}, true)
	return nil
}

type s3m struct{ s3iface.S3API }

func (s3m) ListBuckets(*s3.ListBucketsInput) (*s3.ListBucketsOutput, error) {
	return &s3.ListBucketsOutput{Buckets: []*s3.Bucket{{Name: aws.String("b-1")}}}, nil
}

func (s3m) GetBucketTagging(*s3.GetBucketTaggingInput) (*s3.GetBucketTaggingOutput, error) {
	var ts []*s3.Tag
	for _, t := range tags {
		ts = append(ts, &s3.Tag{Key: aws.String(t.k), Value: aws.String(t.v)})
	}
	return &s3.GetBucketTaggingOutput{TagSet: ts}, nil
}

type lambdam struct{ lambdaiface.LambdaAPI }

func (lambdam) ListFunctionsPages(_ *lambda.ListFunctionsInput, f func(*lambda.ListFunctionsOutput, bool) bool) error {
	f(&lambda.ListFunctionsOutput{Functions: []*lambda.FunctionConfiguration{{FunctionArn: aws.String("arn:l-1")}}}, true)
	return nil
}

func (lambdam) ListTags(*lambda.ListTagsInput) (*lambda.ListTagsOutput, error) {
	m := map[string]*string{}
	for _, t := range tags {
		m[t.k] = aws.String(t.v)
	}
	return &lambda.ListTagsOutput{Tags: m}, nil
}

type asgm struct{ autoscalingiface.AutoScalingAPI }

func (asgm) DescribeAutoScalingGroupsPages(_ *autoscaling.DescribeAutoScalingGroupsInput, f func(*autoscaling.DescribeAutoScalingGroupsOutput, bool) bool) error {
	var ts []*autoscaling.TagDescription
	for _, t := range tags {
		ts = append(ts, &autoscaling.TagDescription{Key: aws.String(t.k), Value: aws.String(t.v), PropagateAtLaunch: aws.Bool(true)})
	}
	f(&autoscaling.DescribeAutoScalingGroupsOutput{AutoScalingGroups: []*autoscaling.Group{{AutoScalingGroupName: aws.String("asg-1"), Tags: ts}}}, true)
	return nil
}

// Fuzz: data[0] picks the resource type; the rest is "<tags flag>\n<key>\n<value>\n<key>\n<value>…".
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	sel := int(data[0]) % 4
	lines := strings.Split(string(data[1:]), "\n")
	flag := lines[0]
	tags = nil
	for i := 1; i+1 < len(lines); i += 2 {
		tags = append(tags, kv{lines[i], lines[i+1]})
	}

	var rows [][]string
	var id string
	switch sel {
	case 0:
		rows, id = pkg.ParseEC2Tags(flag, ec2m{}), "i-1"
	case 1:
		rows, id = pkg.ParseS3Tags(flag, s3m{}), "b-1"
	case 2:
		rows, id = pkg.ParseLambdaFunctionTags(flag, lambdam{}), "arn:l-1"
	default:
		rows, id = pkg.ParseASGTags(flag, asgm{}), "asg-1"
	}

	// Oracle: header = id column + the split flag; one row for the one resource, the same
	// width, id first, and each cell the (last-wins) tag value for that header name.
	names := strings.Split(flag, ",")
	if len(rows) != 2 || len(rows[0]) != len(names)+1 || len(rows[1]) != len(rows[0]) {
		panic(fmt.Sprintf("bad shape: %d rows", len(rows)))
	}
	for i, n := range names {
		if rows[0][i+1] != n {
			panic("wrong header")
		}
	}
	if rows[1][0] != id {
		panic("wrong id column")
	}
	exp := map[string]string{}
	for _, t := range tags {
		exp[t.k] = t.v
	}
	for i, n := range names {
		want := exp[n]
		if sel == 3 {
			if _, ok := exp[n]; ok {
				want += "|Propagate=true"
			}
		}
		if rows[1][i+1] != want {
			panic(fmt.Sprintf("wrong value for %q: %q != %q", n, rows[1][i+1], want))
		}
	}
	return 0
}
