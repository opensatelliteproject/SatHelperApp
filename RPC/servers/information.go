package servers

import (
	"context"

	"github.com/opensatelliteproject/SatHelperApp/RPC/sathelperapp"
	"google.golang.org/protobuf/types/known/emptypb"
)

type InformationFetcher interface {
	GetStatistics() (*sathelperapp.StatData, error)
	GetConsoleLines() (*sathelperapp.ConsoleData, error)
}

type informationServer struct {
	sathelperapp.UnimplementedInformationServer
	infoSource InformationFetcher
}

func MakeInformationServer(source InformationFetcher) sathelperapp.InformationServer {
	return &informationServer{
		infoSource: source,
	}
}

func (s *informationServer) GetStatistics(context.Context, *emptypb.Empty) (*sathelperapp.StatData, error) {
	return s.infoSource.GetStatistics()
}

func (s *informationServer) GetConsoleLines(context.Context, *emptypb.Empty) (*sathelperapp.ConsoleData, error) {
	return s.infoSource.GetConsoleLines()
}
