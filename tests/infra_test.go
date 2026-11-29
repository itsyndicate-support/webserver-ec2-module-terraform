package tests

import (
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	terraaws "github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/require"
)

type EnvironmentConfig struct {
	Environment        string   `hcl:"environment"`
	HTTPInstanceType   string   `hcl:"http_instance_type"`
	DBInstanceType     string   `hcl:"db_instance_type"`
	HTTPRootVolumeSize int32    `hcl:"http_root_volume_size"`
	DBRootVolumeSize   int32    `hcl:"db_root_volume_size"`
	HTTPInstanceNames  []string `hcl:"http_instance_names"`
	DBInstanceNames    []string `hcl:"db_instance_names"`
}

func TestInfrastructure(t *testing.T) {
	ctx := t.Context()

	region := os.Getenv("AWS_REGION")
	require.NotEmpty(t, region)

	environment := os.Getenv("TF_ENVIRONMENT")

	files := map[string]string{
		"test":       "../infrastructure/environments/test.tfvars",
		"production": "../infrastructure/environments/prod.tfvars",
	}

	path, exists := files[environment]
	require.True(t, exists, "Unsupported environment: %s", environment)

	content, err := os.ReadFile(path)
	require.NoError(t, err)

	file, diagnostics := hclsyntax.ParseConfig(
		content, path, hcl.InitialPos,
	)
	require.False(t, diagnostics.HasErrors(), diagnostics.Error())

	var config EnvironmentConfig

	diagnostics = gohcl.DecodeBody(file.Body, nil, &config)
	require.False(t, diagnostics.HasErrors(), diagnostics.Error())

	require.Equal(t, environment, config.Environment)

	options := &terraform.Options{
		TerraformDir: "../infrastructure",
	}

	client := terraaws.NewEc2ClientContext(t, ctx, region)

	groups := []struct {
		output       string
		names        []string
		cidr         string
		db           bool
		instanceType string
		volumeSize   int32
	}{
		{
			"http_ip",
			config.HTTPInstanceNames,
			"192.168.1.0/24",
			false,
			config.HTTPInstanceType,
			config.HTTPRootVolumeSize,
		},
		{
			"db_ip",
			config.DBInstanceNames,
			"192.168.2.0/24",
			true,
			config.DBInstanceType,
			config.DBRootVolumeSize,
		},
	}

	var vpcID string

	for _, group := range groups {
		t.Run(group.output, func(t *testing.T) {
			instances := terraform.OutputMapContext(
				t, ctx, options, group.output,
			)

			require.Len(t, instances, len(group.names))

			var actualNames []string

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

				require.Equal(t, group.instanceType,
					string(instance.InstanceType))

				for _, tag := range instance.Tags {
					if aws.ToString(tag.Key) == "Name" {
						actualNames = append(
							actualNames, aws.ToString(tag.Value),
						)
					}
				}

				var rootVolumeID string

				for _, device := range instance.BlockDeviceMappings {
					if aws.ToString(device.DeviceName) ==
						aws.ToString(instance.RootDeviceName) &&
						device.Ebs != nil {

						rootVolumeID = aws.ToString(device.Ebs.VolumeId)
						break
					}
				}

				require.NotEmpty(t, rootVolumeID)

				volumes, err := client.DescribeVolumes(ctx,
					&ec2.DescribeVolumesInput{
						VolumeIds: []string{rootVolumeID},
					},
				)

				require.NoError(t, err)
				require.Len(t, volumes.Volumes, 1)

				require.Equal(t, group.volumeSize,
					aws.ToInt32(volumes.Volumes[0].Size))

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

			require.ElementsMatch(t, group.names, actualNames)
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
