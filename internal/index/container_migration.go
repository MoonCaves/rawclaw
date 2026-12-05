package index

import (
	"github.com/MoonCaves/rawclaw/internal/lifecycle"
	"github.com/MoonCaves/rawclaw/internal/source"
)

// Lifted from Eurekaimer/TOUKO internal/app/reindex.go L92-L106.
// rawclaw: validate each selected container on consumption. A payload error
// aborts the replacement before it can commit.
func readReplacementContainers(cs []source.Container, msgs MessagesFunc, sourceID, origin string, write func(reindexContainerParams) error) error {
	tombstones, err := lifecycle.LoadTombstones("")
	if err != nil {
		return err
	}
	for _, c := range cs {
		if isMember(tombstones, c.ID) {
			continue
		}
		mtime, size, fp, err := backingFileState(backingFilePath(c.Path))
		if err != nil {
			return err
		}
		messages, err := msgs(c)
		if err != nil {
			return err
		}
		FullReindexCount.Add(1)
		err = write(reindexContainerParams{
			container: c, messages: messages, sourceID: sourceID, origin: origin,
			path: realpath(c.Path), mtime: mtime, size: size, fingerprint: fp,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
