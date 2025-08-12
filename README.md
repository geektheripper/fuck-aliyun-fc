# Get Client IP From Function Compute Services

```bash
# AWS Lambda
curl https://5zt6af22vaj5yqk3oobewga7mm0ffmrf.lambda-url.ap-east-1.on.aws
# => my real ip

# Cloudflare
curl https://myip.geektr.workers.dev
# => my real ip

# Aliyun FC
curl https://myip-bjuncnalna.cn-shanghai.fcapp.run
# => 172.16.31.58 😂
```

## Build

```bash
# AWS Lambda
CGO_ENABLED=0 GOARCH=arm64 go build -tags lambda.norpc -o bootstrap ./aws-lambda && zip -r aws-lambda-arm64.zip bootstrap && rm bootstrap

# Cloudflare
pnpx wrangler deploy

# Aliyun FC
CGO_ENABLED=0 go build -o main ./aliyun-fc && zip -r aliyun-fc.zip main && rm main
```

## Compare

![](./fc-compare.png)

云研丁真，鉴定为抄都抄不明白。