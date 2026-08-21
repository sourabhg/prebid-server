package deepintent

import (
	"testing"

	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/prebid/prebid-server/v4/adapters/adapterstest"
	"github.com/prebid/prebid-server/v4/config"
	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/stretchr/testify/assert"
)

func TestJsonSamples(t *testing.T) {
	bidder, buildErr := Builder(openrtb_ext.BidderDeepintent, config.Adapter{
		Endpoint: "https://prebid.deepintent.com/prebid"}, config.Server{ExternalUrl: "http://hosturl.com", GvlID: 1, DataCenter: "2"})

	if buildErr != nil {
		t.Fatalf("Builder returned unexpected error %v", buildErr)
	}

	adapterstest.RunJSONBidderTest(t, "deepintenttest", bidder)
}

func TestGetMediaTypeForBid(t *testing.T) {
	tests := []struct {
		name     string
		bid      openrtb2.Bid
		wantType openrtb_ext.BidType
		wantErr  bool
	}{
		{
			name:     "banner_mtype",
			bid:      openrtb2.Bid{MType: openrtb2.MarkupBanner},
			wantType: openrtb_ext.BidTypeBanner,
			wantErr:  false,
		},
		{
			name:     "video_mtype",
			bid:      openrtb2.Bid{MType: openrtb2.MarkupVideo},
			wantType: openrtb_ext.BidTypeVideo,
			wantErr:  false,
		},
		{
			name:     "zero_mtype",
			bid:      openrtb2.Bid{ImpID: "imp-1"},
			wantType: "",
			wantErr:  true,
		},
		{
			name:     "unsupported_mtype",
			bid:      openrtb2.Bid{MType: 99, ImpID: "imp-1"},
			wantType: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bidType, err := getMediaTypeForBid(&tt.bid)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantType, bidType)
		})
	}
}

func TestValidateImp(t *testing.T) {
	w300 := int64(300)
	h250 := int64(250)

	tests := []struct {
		name    string
		imp     openrtb2.Imp
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid_banner_only",
			imp: openrtb2.Imp{
				ID: "imp-1",
				Banner: &openrtb2.Banner{
					W: &w300,
					H: &h250,
				},
			},
			wantErr: false,
		},
		{
			name: "valid_video_only",
			imp: openrtb2.Imp{
				ID: "imp-1",
				Video: &openrtb2.Video{
					MIMEs: []string{"video/mp4"},
				},
			},
			wantErr: false,
		},
		{
			name: "valid_multi_format",
			imp: openrtb2.Imp{
				ID: "imp-1",
				Banner: &openrtb2.Banner{
					W: &w300,
					H: &h250,
				},
				Video: &openrtb2.Video{
					MIMEs: []string{"video/mp4"},
				},
			},
			wantErr: false,
		},
		{
			name:    "no_media_type",
			imp:     openrtb2.Imp{ID: "imp-1"},
			wantErr: true,
			errMsg:  "DeepIntent only supports Banner and Video media types. Ignoring ImpID=imp-1",
		},
		{
			name: "multi_format_invalid_video_mimes",
			imp: openrtb2.Imp{
				ID: "imp-1",
				Banner: &openrtb2.Banner{
					W: &w300,
					H: &h250,
				},
				Video: &openrtb2.Video{},
			},
			wantErr: true,
			errMsg:  "Video: missing required field mimes for ImpID=imp-1",
		},
		{
			name: "multi_format_invalid_banner_no_format",
			imp: openrtb2.Imp{
				ID:     "imp-1",
				Banner: &openrtb2.Banner{},
				Video: &openrtb2.Video{
					MIMEs: []string{"video/mp4"},
				},
			},
			wantErr: true,
			errMsg:  "At least one size is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateImp(&tt.imp)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateVideo(t *testing.T) {
	tests := []struct {
		name    string
		imp     openrtb2.Imp
		wantErr bool
	}{
		{
			name: "valid_mimes",
			imp: openrtb2.Imp{
				ID:    "imp-1",
				Video: &openrtb2.Video{MIMEs: []string{"video/mp4"}},
			},
			wantErr: false,
		},
		{
			name: "empty_mimes",
			imp: openrtb2.Imp{
				ID:    "imp-1",
				Video: &openrtb2.Video{},
			},
			wantErr: true,
		},
		{
			name: "nil_mimes",
			imp: openrtb2.Imp{
				ID:    "imp-1",
				Video: &openrtb2.Video{MIMEs: nil},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateVideo(&tt.imp)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBuildImpBanner(t *testing.T) {
	w300 := int64(300)
	h250 := int64(250)

	tests := []struct {
		name    string
		imp     openrtb2.Imp
		wantErr bool
		wantW   *int64
		wantH   *int64
	}{
		{
			name: "w_h_already_set",
			imp: openrtb2.Imp{
				Banner: &openrtb2.Banner{
					W: &w300,
					H: &h250,
				},
			},
			wantErr: false,
			wantW:   &w300,
			wantH:   &h250,
		},
		{
			name: "w_h_nil_with_formats",
			imp: openrtb2.Imp{
				Banner: &openrtb2.Banner{
					Format: []openrtb2.Format{
						{W: 300, H: 250},
						{W: 728, H: 90},
					},
				},
			},
			wantErr: false,
			wantW:   ptrInt64(300),
			wantH:   ptrInt64(250),
		},
		{
			name: "w_h_nil_no_formats",
			imp: openrtb2.Imp{
				Banner: &openrtb2.Banner{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := buildImpBanner(&tt.imp)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, *tt.wantW, *tt.imp.Banner.W)
				assert.Equal(t, *tt.wantH, *tt.imp.Banner.H)
			}
		})
	}
}

func ptrInt64(v int64) *int64 {
	return &v
}
