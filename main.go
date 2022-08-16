package main

import (
	"context"
	"fmt"
	"io"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/packfile"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	"github.com/go-git/go-git/v5/storage/memory"
)

func toStorage(r io.Reader) {
	/*
		b, err := io.ReadAll(r)
		if err != nil {
			fmt.Println("ReadAll failed: ", err)
			return
		}
		buf := bytes.NewBuffer(b)
	*/
	storage := memory.NewStorage()
	err := packfile.UpdateObjectStorage(storage, r)
	if err != nil {
		fmt.Println("UpdateObjectStorage failed: ", err)
		return
	}
	c2r := make(map[string]*object.Tree)
	for k, _ := range storage.Commits {
		//fmt.Println("commit:", k, c.Hash().String())

		commit, err := object.GetCommit(storage, k)
		if err != nil {
			fmt.Println("DecodeCommit failed: ", err)
			return
		}
		fmt.Println("commit:", k, "message: ", commit.Message)

		tree, err := commit.Tree()
		if err != nil {
			fmt.Println("Tree failed: ", err)
			continue
		}
		c2r[k.String()] = tree
	}
	diff(c2r)
}

func diff(c2r map[string]*object.Tree) {

	t06 := c2r["06ab4ff4fa55b9a625113107261ecdc8a9bfffad"]
	t0d := c2r["0dfe6761f417e409fce766e8d41ef15faf2fe24b"]

	changes, err := object.DiffTree(t06, t0d) //t06.Diff(t0d)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, change := range changes {
		from, to, err := change.Files()
		if err != nil {
			fmt.Println("change.Files() failed", err)
			return
		}

		a, err := change.Action()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("file name: ", to.Name, "file mode: ", to.Mode, "action: ", a.String())
		content, err := from.Contents()
		if err != nil {
			fmt.Println("from.Contents() failed", err)
			return
		}
		fmt.Println("from content: ", content)
		content, _ = to.Contents()
		fmt.Println("to content: ", content)
		p, err := change.Patch()
		if err != nil {
			fmt.Println("change.Patch failed", err)
			return
		}
		fmt.Println("patch: ", p.String())
	}
}

func advRefs(se transport.Session) error {
	advrefs, err := se.AdvertisedReferences()
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Println("=== Reference ===")
	for k, hash := range advrefs.References {
		fmt.Println(k, "Hash: ", hash.String())
	}

	fmt.Println("=== Peeled ===")
	for k, hash := range advrefs.Peeled {
		fmt.Println(k, "Hash: ", hash.String())
	}

	fmt.Println("=== Shallows ===")
	for _, hash := range advrefs.Shallows {
		fmt.Println("Hash: ", hash.String())
	}

	return nil
}

func newSession() (transport.UploadPackSession, error) {
	url := fmt.Sprintf("https://x-access-token:%s@github.com/netskope-ecosystems/test-repo.git", "your_token")
	ep, err := transport.NewEndpoint(url)
	if err != nil {
		return nil, err
	}

	tr, err := client.NewClient(ep)
	if err != nil {
		return nil, err
	}

	var emptyAuth transport.AuthMethod
	se, err := tr.NewUploadPackSession(ep, emptyAuth)
	if err != nil {
		return nil, err
	}

	return se, nil
}

func main() {

	se, err := newSession()
	if err != nil {
		fmt.Println("newSession() failed", err)
		return
	}

	if err := advRefs(se); err != nil {
		return
	}

	req := packp.NewUploadPackRequest()
	req.Haves = append(req.Haves, plumbing.NewHash("a1cc7fff570cf7f3457734b53681bdc1cb5736f6"))
	req.Wants = append(req.Wants, plumbing.NewHash("06ab4ff4fa55b9a625113107261ecdc8a9bfffad"))
	resp, err := se.UploadPack(context.Background(), req)
	if err != nil {
		fmt.Println(err)
		return
	}

	toStorage(resp)
}
