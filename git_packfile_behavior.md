# Get the packfile for only first commit on main branch

1. get packfile from git smart protocol
```go
	req := packp.NewUploadPackRequest()
	// have HEAD^ commit on main branch
	req.Haves = append(req.Haves, plumbing.NewHash("ecd6be9baf5422540d2438a54a510842ed4b174e"))
	// want HEAD commit on main branch
	req.Wants = append(req.Wants, plumbing.NewHash("ffe0f78e53570091910c5d9aaf02f0e972860a56"))

	resp, err := se.UploadPack(context.Background(), req)
	if err != nil {
		fmt.Println(err)
		return
	}
	outfile, _ := os.Create("test_pack.pack")
	_, err = outfile.ReadFrom(resp)
```
2. index packfile through git command
```bash
git index-pack -v test_pack.pack
```

3. check the packfile content
```bash
❯ git verify-pack -v test_pack.pack
ffe0f78e53570091910c5d9aaf02f0e972860a56 commit 743 568 12
1f7a23ee405f0e47d824f46a35dc843d45683c29 tree   1181 729 580
non delta: 2 objects
test_pack.pack: ok
```
We get a commit along with its tree, great!!
However, in order to get commit diff, we need to diff the commit's tree with parent's tree.

So that's try get the first two commits as follows.

# Get the packfile for the first two commits on main branch

1. get packfile from git smart protocol
```go
	req := packp.NewUploadPackRequest()
	// have HEAD^^ commit on main branch
	req.Haves = append(req.Haves, plumbing.NewHash("e344ce3d3726117b0d5a40f89749ef6073ff3282"))
	// want HEAD commit on main branch
	req.Wants = append(req.Wants, plumbing.NewHash("ffe0f78e53570091910c5d9aaf02f0e972860a56"))

	resp, err := se.UploadPack(context.Background(), req)
	if err != nil {
		fmt.Println(err)
		return
	}
	outfile, _ := os.Create("test_pack2.pack")
	_, err = outfile.ReadFrom(resp)
```
2. index packfile through git command
```bash
git index-pack -v test_pack2.pack
```

3. check the packfile content
```bash
❯ git verify-pack -v test_pack2.pack
❯ git verify-pack -v test_pack2.pack
ffe0f78e53570091910c5d9aaf02f0e972860a56 commit 743 568 12
ecd6be9baf5422540d2438a54a510842ed4b174e commit 743 567 580
613623799b446f6e1f61daffae19f3445d882bd2 tree   1181 738 1147
5b24530300b544ab49d94d5ab1427f31ca4d28cc blob   138 79 1885
non delta: 4 objects
test_pack2.pack: ok
```

We get two commits, great, but what the hack we're only getting one tree???

## Dive into what the packfile content

You can clone the `test-repo` and run `git cat-file -p xxxx` to see the hash's content.

* `5b24530300b544ab49d94d5ab1427f31ca4d28cc blob   138 79 1885`
  * ```
    ❯ git cat-file -p 5b24530300b544ab49d94d5ab1427f31ca4d28cc
    Client Bank Account # Credit Card # Steve McCartney 6011125223709063
    Client Bank Account # Credit Card # Steve McCartney 6011125223709063
    ```
    this is basically the content from `ecd6be9baf5422540d2438a54a510842ed4b174e`, second commit.
* `ecd6be9baf5422540d2438a54a510842ed4b174e commit 743 567 580`
  and `613623799b446f6e1f61daffae19f3445d882bd2 tree   1181 738 1147`
  * ```
    ❯ git cat-file -p ecd6be9baf5422540d2438a54a510842ed4b174e
    tree 613623799b446f6e1f61daffae19f3445d882bd2
    parent e344ce3d3726117b0d5a40f89749ef6073ff3282
    ...
    
    Trigger External Domain Policy
    ```
    the tree `613623799b446f6e1f61daffae19f3445d882bd2` belongs to second commit `ecd6be9baf5422540d2438a54a510842ed4b174e`
* `ffe0f78e53570091910c5d9aaf02f0e972860a56 commit 743 568 12`
  * ```
    ❯ git cat-file -p ffe0f78e53570091910c5d9aaf02f0e972860a56
    tree 1f7a23ee405f0e47d824f46a35dc843d45683c29
    parent ecd6be9baf5422540d2438a54a510842ed4b174e
    ...
    
    Trigger Internal Domain Policy
    ```
    The first commit actually point to the tree `1f7a23ee405f0e47d824f46a35dc843d45683c29`, but the tree is not
    returned within the packfile, why?

    It turns out the first commit, and the third commit shared the same tree since there having the identical content.
    ```
    ❯ git cat-file -p e344ce3d3726117b0d5a40f89749ef6073ff3282
    tree 1f7a23ee405f0e47d824f46a35dc843d45683c29
    parent c8585b295222b5dcc45299222e43af69c456728c
    ...
    
    remove credit card information
    ```
    Git smart protocol try to smart here, since client has already told the server it has the third commit. So the
    tree doesn't get returned along with the first commit.

# Use DepthCommits to get the first two commits
```go
	req := packp.NewUploadPackRequest()
	req.Wants = append(req.Wants, plumbing.NewHash("ffe0f78e53570091910c5d9aaf02f0e972860a56"))
	req.Depth = packp.DepthCommits(2)
	if err := req.Capabilities.Add(capability.Shallow); err != nil {
		fmt.Println(err)
		return
	}
	resp, err := se.UploadPack(context.Background(), req)
```
We could get the first two commits with their object trees and we also could do the commit diff.

But when we check the packfile content, we could find out we retrieve almost all blobs in the repo in order to build the correct tree for these two commits. Basically we're doing a shallow clone for the top two commits.

So the size of packfile is equivalent to `git clone --bare`, which is not scalable.
    
# Summary

While fetching data from git server through Git smart protocol, it tries to be smart and only returns the data that's
not on the client side.

In conclusion, unless we maintain the client side's repo state correctly, we won't be able to get the commit diff correctly since the refs in packfile might refer to previous refs.
An alternative is [Use DepthCommits to get the first two commits](#use-depthcommits-to-get-the-first-two-commits), but it's not scalable.

The following objects' references are sharable:
1. tree
   A tree (version of folder) could be referenced by several commits.
2. blob
   A blob (version of file) is basically could be referenced by several commits. Besides, a blob could also be
   referenced by other blob (which stored the diff + reference to parent blob).
   e.g. `033b4468fa6b2a9547a70d88d1bbe8bf3f9ed0d5 blob   9 20 7262 1 b042a60ef7dff760008df33cee372b945b6e884e`

References:
* https://git-scm.com/book/en/v2/Git-Internals-Git-References
* https://git-scm.com/book/en/v2/Git-Internals-Packfiles
