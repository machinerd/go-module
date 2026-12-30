package s3

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Config struct {
	Bucket       string
	SourcePrefix string
	DestPrefix   string
	FilePrefix   string
	CdnUri       string
	Key          string
}

// API S3Service 가 쓰는 S3 호출. AWS SDK for Go v2 의 *s3.Client 가 그대로 만족한다.
// (v1 의 s3iface.S3API 를 대신한다. 테스트에서는 이 두 메서드만 흉내 내면 된다.)
type API interface {
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	CopyObject(ctx context.Context, params *s3.CopyObjectInput, optFns ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
}

type S3Service struct {
	svc    API
	config Config
}

func NewS3Service(svc API, cfg Config) *S3Service {
	return &S3Service{
		svc:    svc,
		config: cfg,
	}
}
