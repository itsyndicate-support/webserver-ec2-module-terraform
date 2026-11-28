package tests

import (
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	terraaws "github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/require"
)

func TestInfrastructure(t *testing.T) {
	ctx := t.Context()
	region := os.Getenv("AWS_REGION")
	require.NotEmpty(t, region)

	options := &terraform.Options{
		TerraformDir: "../infrastructure",
	}

	client := terraaws.NewEc2ClientContext(t, ctx, region)

	groups := []struct {
		output string
		count  int
		cidr   string
		db     bool
	}{
		{"http_ip", 2, "192.168.1.0/24", false},
		{"db_ip", 3, "192.168.2.0/24", true},
	}

	var vpcID string

	for _, group := range groups {
		t.Run(group.output, func(t *testing.T) {
			instances := terraform.OutputMapContext(
				t, ctx, options, group.output,
			)

			require.Len(t, instances, group.count)

			for id, ip := range instances {
				result, err := client.DescribeInstances(ctx,
					&ec2.DescribeInstancesInput{
						InstanceIds: []string{id},
					},
				)

				require.NoError(t, err)
				require.Len(t, result.Reservations, 1)
				require.Len(t, result.Reservations[0].Instances, 1)

				instance := result.Reservations[0].Instances[0]

				require.Equal(t, types.InstanceStateNameRunning,
					instance.State.Name)
				require.Equal(t, ip,
					aws.ToString(instance.PrivateIpAddress))

				if vpcID == "" {
					vpcID = aws.ToString(instance.VpcId)
				}

				require.Equal(t, vpcID,
					aws.ToString(instance.VpcId))

				subnets, err := client.DescribeSubnets(ctx,
					&ec2.DescribeSubnetsInput{
						SubnetIds: []string{
							aws.ToString(instance.SubnetId),
						},
					},
				)

				require.NoError(t, err)
				require.Len(t, subnets.Subnets, 1)
				require.Equal(t, group.cidr,
					aws.ToString(subnets.Subnets[0].CidrBlock))

				if group.db {
					require.Empty(t, instance.PublicIpAddress)

					for _, eni := range instance.NetworkInterfaces {
						require.Empty(t, eni.Ipv6Addresses)

						if eni.Association != nil {
							require.Empty(t, eni.Association.PublicIp)
						}
					}
				}
			}
		})
	}

	require.NotEmpty(t, vpcID)

	vpcs, err := client.DescribeVpcs(ctx,
		&ec2.DescribeVpcsInput{
			VpcIds: []string{vpcID},
		},
	)

	require.NoError(t, err)
	require.Len(t, vpcs.Vpcs, 1)
	require.Equal(t, "192.168.0.0/16",
		aws.ToString(vpcs.Vpcs[0].CidrBlock))
}
