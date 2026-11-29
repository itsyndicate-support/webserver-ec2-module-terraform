data "aws_iam_policy_document" "backend_trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type = "AWS"
      identifiers = [
        aws_iam_role.plan_role.arn,
        aws_iam_role.deploy_role.arn
      ]
    }
  }
}

resource "aws_iam_role" "backend_role" {
  name               = "terraform-backend-role"
  assume_role_policy = data.aws_iam_policy_document.backend_trust.json
}

data "aws_iam_policy_document" "backend_state_permissions" {
  statement {
    effect    = "Allow"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.terraform_state.arn]
  }

  statement {
    effect = "Allow"

    actions = [
      "s3:GetObject",
      "s3:PutObject"
    ]

    resources = [
      "${aws_s3_bucket.terraform_state.arn}/test/terraform.tfstate",
      "${aws_s3_bucket.terraform_state.arn}/production/terraform.tfstate"
    ]
  }
}

resource "aws_iam_role_policy" "backend_state_policy" {
  name   = "terraform-backend-policy"
  role   = aws_iam_role.backend_role.name
  policy = data.aws_iam_policy_document.backend_state_permissions.json
}