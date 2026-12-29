// Package tagresources fuzzes the bulk Tag* functions of pkg (CSV rows -> AWS tagging calls)
// with in-memory clients. The first input byte selects the function, the rest is the CSV file.
package tagresources

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go/service/autoscaling"
	"github.com/aws/aws-sdk-go/service/autoscaling/autoscalingiface"
	"github.com/aws/aws-sdk-go/service/cloudfront"
	"github.com/aws/aws-sdk-go/service/cloudfront/cloudfrontiface"
	"github.com/aws/aws-sdk-go/service/cloudwatch"
	"github.com/aws/aws-sdk-go/service/cloudwatch/cloudwatchiface"
	"github.com/aws/aws-sdk-go/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go/service/cloudwatchlogs/cloudwatchlogsiface"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/aws/aws-sdk-go/service/ec2/ec2iface"
	"github.com/aws/aws-sdk-go/service/ecr"
	"github.com/aws/aws-sdk-go/service/ecr/ecriface"
	"github.com/aws/aws-sdk-go/service/elbv2"
	"github.com/aws/aws-sdk-go/service/elbv2/elbv2iface"
	"github.com/aws/aws-sdk-go/service/firehose"
	"github.com/aws/aws-sdk-go/service/firehose/firehoseiface"
	"github.com/aws/aws-sdk-go/service/iam"
	"github.com/aws/aws-sdk-go/service/iam/iamiface"
	"github.com/aws/aws-sdk-go/service/kinesis"
	"github.com/aws/aws-sdk-go/service/kinesis/kinesisiface"
	"github.com/aws/aws-sdk-go/service/lambda"
	"github.com/aws/aws-sdk-go/service/lambda/lambdaiface"
	"github.com/aws/aws-sdk-go/service/rds"
	"github.com/aws/aws-sdk-go/service/rds/rdsiface"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"
	"github.com/aws/aws-sdk-go/service/wafv2"
	"github.com/aws/aws-sdk-go/service/wafv2/wafv2iface"
	"github.com/mpostument/awstaghelper/pkg"
)

// call is one tagging request as the mock saw it.
type call struct {
	id string
	kv [][2]string
}

// calls is reset at the start of every input.
var calls []call

func s(p *string) string {
	if p == nil {
		panic("nil string pointer passed to the AWS client")
	}
	return *p
}

type ec2m struct{ ec2iface.EC2API }

func (ec2m) CreateTags(in *ec2.CreateTagsInput) (*ec2.CreateTagsOutput, error) {
	c := call{id: s(in.Resources[0])}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &ec2.CreateTagsOutput{}, nil
}

type s3m struct{ s3iface.S3API }

func (s3m) PutBucketTagging(in *s3.PutBucketTaggingInput) (*s3.PutBucketTaggingOutput, error) {
	c := call{id: s(in.Bucket)}
	for _, t := range in.Tagging.TagSet {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &s3.PutBucketTaggingOutput{}, nil
}

type lambdam struct{ lambdaiface.LambdaAPI }

func (lambdam) TagResource(in *lambda.TagResourceInput) (*lambda.TagResourceOutput, error) {
	c := call{id: s(in.Resource)}
	for k, v := range in.Tags {
		c.kv = append(c.kv, [2]string{k, s(v)})
	}
	calls = append(calls, c)
	return &lambda.TagResourceOutput{}, nil
}

type iamm struct{ iamiface.IAMAPI }

func (iamm) TagUser(in *iam.TagUserInput) (*iam.TagUserOutput, error) {
	c := call{id: s(in.UserName)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &iam.TagUserOutput{}, nil
}

func (iamm) TagRole(in *iam.TagRoleInput) (*iam.TagRoleOutput, error) {
	c := call{id: s(in.RoleName)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &iam.TagRoleOutput{}, nil
}

type kinesism struct{ kinesisiface.KinesisAPI }

func (kinesism) AddTagsToStream(in *kinesis.AddTagsToStreamInput) (*kinesis.AddTagsToStreamOutput, error) {
	c := call{id: s(in.StreamName)}
	for k, v := range in.Tags {
		c.kv = append(c.kv, [2]string{k, s(v)})
	}
	calls = append(calls, c)
	return &kinesis.AddTagsToStreamOutput{}, nil
}

type firehosem struct{ firehoseiface.FirehoseAPI }

func (firehosem) TagDeliveryStream(in *firehose.TagDeliveryStreamInput) (*firehose.TagDeliveryStreamOutput, error) {
	c := call{id: s(in.DeliveryStreamName)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &firehose.TagDeliveryStreamOutput{}, nil
}

type cwm struct{ cloudwatchiface.CloudWatchAPI }

func (cwm) TagResource(in *cloudwatch.TagResourceInput) (*cloudwatch.TagResourceOutput, error) {
	c := call{id: s(in.ResourceARN)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &cloudwatch.TagResourceOutput{}, nil
}

type cwlm struct{ cloudwatchlogsiface.CloudWatchLogsAPI }

func (cwlm) TagResource(in *cloudwatchlogs.TagResourceInput) (*cloudwatchlogs.TagResourceOutput, error) {
	c := call{id: s(in.ResourceArn)}
	for k, v := range in.Tags {
		c.kv = append(c.kv, [2]string{k, s(v)})
	}
	calls = append(calls, c)
	return &cloudwatchlogs.TagResourceOutput{}, nil
}

type wafm struct{ wafv2iface.WAFV2API }

func (wafm) TagResource(in *wafv2.TagResourceInput) (*wafv2.TagResourceOutput, error) {
	c := call{id: s(in.ResourceARN)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &wafv2.TagResourceOutput{}, nil
}

type asgm struct{ autoscalingiface.AutoScalingAPI }

func (asgm) CreateOrUpdateTags(in *autoscaling.CreateOrUpdateTagsInput) (*autoscaling.CreateOrUpdateTagsOutput, error) {
	// ASG tags are sent for every row in one call; split them back by resource id.
	var cur *call
	for _, t := range in.Tags {
		if cur == nil || cur.id != s(t.ResourceId) {
			calls = append(calls, call{id: s(t.ResourceId)})
			cur = &calls[len(calls)-1]
		}
		if t.PropagateAtLaunch == nil {
			panic("nil PropagateAtLaunch")
		}
		cur.kv = append(cur.kv, [2]string{s(t.Key), s(t.Value)})
	}
	return &autoscaling.CreateOrUpdateTagsOutput{}, nil
}

type cfm struct{ cloudfrontiface.CloudFrontAPI }

func (cfm) TagResource(in *cloudfront.TagResourceInput) (*cloudfront.TagResourceOutput, error) {
	c := call{id: s(in.Resource)}
	for _, t := range in.Tags.Items {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &cloudfront.TagResourceOutput{}, nil
}

type ecrm struct{ ecriface.ECRAPI }

func (ecrm) TagResource(in *ecr.TagResourceInput) (*ecr.TagResourceOutput, error) {
	c := call{id: s(in.ResourceArn)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &ecr.TagResourceOutput{}, nil
}

type elbm struct{ elbv2iface.ELBV2API }

func (elbm) AddTags(in *elbv2.AddTagsInput) (*elbv2.AddTagsOutput, error) {
	c := call{id: s(in.ResourceArns[0])}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &elbv2.AddTagsOutput{}, nil
}

type rdsm struct{ rdsiface.RDSAPI }

func (rdsm) AddTagsToResource(in *rds.AddTagsToResourceInput) (*rds.AddTagsToResourceOutput, error) {
	c := call{id: s(in.ResourceName)}
	for _, t := range in.Tags {
		c.kv = append(c.kv, [2]string{s(t.Key), s(t.Value)})
	}
	calls = append(calls, c)
	return &rds.AddTagsToResourceOutput{}, nil
}

// fn is one Tag* function under test; asMap marks the ones whose tags are a Go map
// (duplicate header names collapse and order is lost); asg strips "|Propagate=…".
type fn struct {
	run   func(rows [][]string)
	asMap bool
	asg   bool
}

var fns = []fn{
	{run: func(r [][]string) { pkg.TagEBSVolumes(r, ec2m{}) }},
	{run: func(r [][]string) { pkg.TagSecurityGroups(r, ec2m{}) }},
	{run: func(r [][]string) { pkg.TagSnapshot(r, ec2m{}) }},
	{run: func(r [][]string) { pkg.TagS3(r, s3m{}) }},
	{run: func(r [][]string) { pkg.TagLambda(r, lambdam{}) }, asMap: true},
	{run: func(r [][]string) { pkg.TagIamUser(r, iamm{}) }},
	{run: func(r [][]string) { pkg.TagIamRole(r, iamm{}) }},
	{run: func(r [][]string) { pkg.TagKinesisStream(r, kinesism{}) }, asMap: true},
	{run: func(r [][]string) { pkg.TagFirehose(r, firehosem{}) }},
	{run: func(r [][]string) { pkg.TagCloudWatchAlarm(r, cwm{}) }},
	{run: func(r [][]string) { pkg.TagCloudWatchLogGroups(r, cwlm{}) }, asMap: true},
	{run: func(r [][]string) { pkg.TagWebACL(r, wafm{}) }},
	{run: func(r [][]string) { pkg.TagASG(r, asgm{}) }, asg: true},
	{run: func(r [][]string) { pkg.TagDistribution(r, cfm{}) }},
	{run: func(r [][]string) { pkg.TagEcrRepo(r, ecrm{}) }},
	{run: func(r [][]string) { pkg.TagElbV2(r, elbm{}) }},
	{run: func(r [][]string) { pkg.TagRDS(r, rdsm{}) }},
}

// Fuzz: data[0] picks the Tag* function, data[1:] is the CSV file content.
func Fuzz(data []byte) int {
	if len(data) < 1 {
		return -1
	}
	f := fns[int(data[0])%len(fns)]
	// pkg.ReadCsv (the only producer of Tag* input) uses encoding/csv with default
	// settings, so the rows are rectangular; it log.Fatal()s on a malformed file.
	rows, err := csv.NewReader(bytes.NewReader(data[1:])).ReadAll()
	if err != nil {
		return -1
	}
	calls = nil
	f.run(rows)

	if f.asg && len(rows) > 0 && len(rows[0]) < 2 {
		// No tag columns: TagASG sends empty tag lists, which asgm cannot attribute to a row.
		return 0
	}
	want := 0
	if len(rows) > 1 {
		want = len(rows) - 1
	}
	if len(calls) != want {
		panic(fmt.Sprintf("got %d tagging calls, want %d", len(calls), want))
	}
	for i, c := range calls {
		row := rows[i+1]
		if c.id != row[0] {
			panic("wrong resource id")
		}
		if f.asMap {
			exp := map[string]string{}
			for j := 1; j < len(rows[0]); j++ {
				exp[rows[0][j]] = row[j]
			}
			if len(c.kv) != len(exp) {
				panic("wrong tag count")
			}
			for _, p := range c.kv {
				if v, ok := exp[p[0]]; !ok || v != p[1] {
					panic("wrong tag key/value")
				}
			}
			continue
		}
		if len(c.kv) != len(rows[0])-1 {
			panic("wrong tag count")
		}
		for j, p := range c.kv {
			v := row[j+1]
			if f.asg {
				v = strings.Split(v, "|Propagate=")[0]
			}
			if p[0] != rows[0][j+1] || p[1] != v {
				panic("wrong tag key/value")
			}
		}
	}
	return 0
}
