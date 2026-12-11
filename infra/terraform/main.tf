# docs/08「環境」の3台構成: 負荷生成（k6）→ APIサーバー（実装1つだけ）→ DB（PostgreSQL）。
# 3台は同じAZのクラスタープレイスメントグループに置き、プライベートIPを固定する。

locals {
  vpc_cidr    = "10.42.0.0/16"
  subnet_cidr = "10.42.1.0/24"
  ips = {
    loadgen = "10.42.1.10"
    api     = "10.42.1.20"
    db      = "10.42.1.30"
  }
  instance_types = {
    loadgen = var.loadgen_instance_type
    api     = var.api_instance_type
    db      = var.db_instance_type
  }
}

# ---- AZ: 3種類のインスタンスをすべて出せるAZのうち、名前順で最初のもの ----

data "aws_ec2_instance_type_offerings" "this" {
  for_each      = toset(values(local.instance_types))
  location_type = "availability-zone"

  filter {
    name   = "instance-type"
    values = [each.value]
  }
}

locals {
  az = sort(setintersection([for o in data.aws_ec2_instance_type_offerings.this : o.locations]...))[0]
}

# ---- AMI: Ubuntu 26.04 LTS（Canonical 公式） ----

data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"]

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-*-26.04-amd64-server-*"]
  }

  filter {
    name   = "architecture"
    values = ["x86_64"]
  }
}

# ---- ネットワーク ----

resource "aws_vpc" "this" {
  cidr_block           = local.vpc_cidr
  enable_dns_hostnames = true
  tags                 = { Name = var.name }
}

resource "aws_internet_gateway" "this" {
  vpc_id = aws_vpc.this.id
  tags   = { Name = var.name }
}

resource "aws_subnet" "this" {
  vpc_id                  = aws_vpc.this.id
  cidr_block              = local.subnet_cidr
  availability_zone       = local.az
  map_public_ip_on_launch = true
  tags                    = { Name = var.name }
}

resource "aws_route_table" "this" {
  vpc_id = aws_vpc.this.id

  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.this.id
  }

  tags = { Name = var.name }
}

resource "aws_route_table_association" "this" {
  subnet_id      = aws_subnet.this.id
  route_table_id = aws_route_table.this.id
}

# 3台の間はすべて許可し、外からは SSH だけ受ける
resource "aws_security_group" "this" {
  name   = var.name
  vpc_id = aws_vpc.this.id
  tags   = { Name = var.name }
}

resource "aws_vpc_security_group_ingress_rule" "internal" {
  security_group_id            = aws_security_group.this.id
  referenced_security_group_id = aws_security_group.this.id
  ip_protocol                  = "-1"
}

resource "aws_vpc_security_group_ingress_rule" "ssh" {
  for_each          = toset(var.allowed_ssh_cidrs)
  security_group_id = aws_security_group.this.id
  cidr_ipv4         = each.value
  ip_protocol       = "tcp"
  from_port         = 22
  to_port           = 22
}

resource "aws_vpc_security_group_egress_rule" "all" {
  security_group_id = aws_security_group.this.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}

resource "aws_placement_group" "this" {
  name     = var.name
  strategy = "cluster"
}

# ---- 鍵・秘密情報 ----

resource "aws_key_pair" "this" {
  key_name   = var.name
  public_key = file(pathexpand(var.ssh_public_key_path))
}

# 負荷生成VMから APIサーバー・DB を操作する（コンテナの起動、PostgreSQL の再起動）ための鍵
resource "tls_private_key" "internal" {
  algorithm = "ED25519"
}

resource "random_password" "db" {
  length  = 32
  special = false
}

resource "random_password" "jwt" {
  length  = 48
  special = false
}

# ---- VM ----

locals {
  common = {
    repo_url            = var.repo_url
    repo_ref            = var.repo_ref
    loadgen_ip          = local.ips.loadgen
    api_ip              = local.ips.api
    db_ip               = local.ips.db
    db_password         = random_password.db.result
    jwt_secret          = random_password.jwt.result
    internal_public_key = trimspace(tls_private_key.internal.public_key_openssh)
  }

  user_data = {
    loadgen = join("\n", [
      templatefile("${path.module}/templates/common.sh.tftpl", merge(local.common, { role = "loadgen" })),
      templatefile("${path.module}/templates/loadgen.sh.tftpl", merge(local.common, {
        internal_private_key = tls_private_key.internal.private_key_openssh
      })),
    ])
    api = join("\n", [
      templatefile("${path.module}/templates/common.sh.tftpl", merge(local.common, { role = "api" })),
      file("${path.module}/templates/api.sh"),
    ])
    db = join("\n", [
      templatefile("${path.module}/templates/common.sh.tftpl", merge(local.common, { role = "db" })),
      templatefile("${path.module}/templates/db.sh.tftpl", local.common),
    ])
  }

  root_volume = {
    loadgen = { size = 100, iops = 3000, throughput = 125 }
    api     = { size = 50, iops = 3000, throughput = 125 }
    # docs/08: gp3（16,000 IOPS / 1,000 MB/s）
    db = { size = var.db_volume_size, iops = 16000, throughput = 1000 }
  }
}

resource "aws_instance" "this" {
  for_each = local.ips

  ami                    = data.aws_ami.ubuntu.id
  instance_type          = local.instance_types[each.key]
  subnet_id              = aws_subnet.this.id
  private_ip             = each.value
  vpc_security_group_ids = [aws_security_group.this.id]
  key_name               = aws_key_pair.this.key_name
  placement_group        = aws_placement_group.this.id
  user_data              = local.user_data[each.key]
  ebs_optimized          = true

  root_block_device {
    volume_type = "gp3"
    volume_size = local.root_volume[each.key].size
    iops        = local.root_volume[each.key].iops
    throughput  = local.root_volume[each.key].throughput
    encrypted   = true
  }

  metadata_options {
    http_tokens = "required"
  }

  tags = { Name = "${var.name}-${each.key}" }

  lifecycle {
    # user_data（パスワードを含む）や AMI の更新で計測中の VM を作り直さない
    ignore_changes = [ami, user_data]
  }
}
