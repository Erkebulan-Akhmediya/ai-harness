package docker

import (
	"code/containers"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

const (
	image         = "yerke-imagines"
	containerName = "yerke-contains"
)

var cli *client.Client

func initClient() error {
	var err error
	cli, err = client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("docker: failed to init client: %s", err)
	}
	return nil
}

func NewContainer() (containers.Container, error) {
	if cli == nil {
		if err := initClient(); err != nil {
			return nil, err
		}
	}

	ctx := context.Background()
	createContRes, err := cli.ContainerCreate(
		ctx,
		client.ContainerCreateOptions{
			Image: image,
			Name:  containerName,
			Config: &container.Config{
				Cmd: []string{"sleep", "infinity"},
				Env: []string{"GH_TOKEN=" + os.Getenv("GH_TOKEN")},
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("docker: failed to create container: %s", err)
	}
	containerID := createContRes.ID

	_, err = cli.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
	if err != nil {
		return nil, fmt.Errorf("docker: failed to start container: %s", err)
	}

	c := dockerContainer{
		id:  containerID,
		ctx: ctx,
	}

	// setup git
	if _, err := c.Exec("gh", "auth", "setup-git"); err != nil {
		return nil, fmt.Errorf("docker: failed to setup git in the container: %s", err)
	}

	log.Println("docker: container created and started")
	return &c, nil
}

type dockerContainer struct {
	id      string
	ctx     context.Context
	workDir string
}

func (c *dockerContainer) Exec(cmd string, args ...string) (string, error) {
	if cmd == "cd" {
		return "", c.cd(args[0])
	}
	cmdSlice := []string{"sh", "-c", cmd + " " + strings.Join(args, " ")}
	exec, err := cli.ExecCreate(
		c.ctx,
		c.id,
		client.ExecCreateOptions{
			WorkingDir:   c.workDir,
			AttachStdout: true,
			AttachStderr: true,
			Cmd:          cmdSlice,
		},
	)
	if err != nil {
		return "", fmt.Errorf("docker: failed to create exec: %s", err)
	}

	attach, err := cli.ExecAttach(c.ctx, exec.ID, client.ExecAttachOptions{})
	if err != nil {
		return "", fmt.Errorf("docker: failed to attach: %s", err)
	}

	res, err := io.ReadAll(attach.Reader)
	if err != nil {
		return "", fmt.Errorf("docker: failed to read cmd result: %s", err)
	}
	return string(res), nil
}

func (c *dockerContainer) cd(dir string) error {
	res, err := c.Exec("cd " + dir + " && pwd")
	if err != nil {
		return fmt.Errorf("docker: failed to cd: %s", err)
	}
	c.workDir = strings.Trim(res, "\000\001\005\n")
	return nil
}

func (c *dockerContainer) Close() error {
	log.Println("docker: stopping a container")
	_, err := cli.ContainerRemove(
		c.ctx,
		c.id,
		client.ContainerRemoveOptions{
			Force: true,
		},
	)
	if err != nil {
		log.Println("docker: failed to stop a container")
	} else {
		log.Println("docker: container has stopped")
	}
	return err
}
