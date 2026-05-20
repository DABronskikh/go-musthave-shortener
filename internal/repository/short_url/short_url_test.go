package short_url

import (
	"reflect"
	"testing"

	"github.com/DABronskikh/go-musthave-shortener/internal/dto"
)

func TestStorage_Create(t *testing.T) {
	type args struct {
		userURL string
	}
	tests := []struct {
		name    string
		s       *Storage
		args    args
		wantErr bool
	}{
		{
			name: "#1. OK",
			s:    NewStorage(),
			args: args{
				userURL: "https://practicum.yandex.ru/",
			},
			wantErr: false,
		},
		//{
		//	name: "#2. Некорректная строка url",
		//	s:    NewStorage(),
		//	args: args{
		//		userURL: "gjhgfjgm",
		//	},
		//	wantErr: true,
		//},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.Create(tt.args.userURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("Storage.Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := reflect.TypeOf(got).String(); got != "dto.ShortURL" {
				t.Errorf("Create() type = %v, want string", got)
			}

			if !(err != nil) && got.FullURL != tt.args.userURL {
				t.Errorf("Create() FullURL = %v, want = %v", got.FullURL, tt.args.userURL)
			}
		})
	}
}

func TestStorage_FindById(t *testing.T) {
	type args struct {
		id string
	}
	tests := []struct {
		name    string
		s       *Storage
		args    args
		want    dto.ShortURL
		wantErr bool
	}{
		{
			name: "#1. OK",
			s: &Storage{
				urlData: map[string]dto.ShortURL{
					"short-url": {ID: "short-url"},
				},
			},
			args: args{
				id: "short-url",
			},
			want:    dto.ShortURL{},
			wantErr: false,
		},
		{
			name: "#2. not found",
			s:    NewStorage(),
			args: args{
				id: "",
			},
			want:    dto.ShortURL{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.FindById(tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("Storage.FindById() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := reflect.TypeOf(got).String(); got != "dto.ShortURL" {
				t.Errorf("Create() type = %v, want string", got)
			}

			if (err != nil) && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Storage.FindById() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStorage_getRandomID(t *testing.T) {
	tests := []struct {
		name    string
		wantLen int
	}{
		{
			name:    "#1. OK",
			wantLen: 8,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStorage()
			got := s.getRandomID()

			if got := len(got); got != tt.wantLen {
				t.Errorf("getRandomID() = %v, wantLen %v", got, tt.wantLen)
			}
		})
	}
}
