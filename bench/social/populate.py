#!/usr/bin/env python3
"""Populate the social benchmark through social_graph and compose_post."""

import argparse
import concurrent.futures
import os
import random
import string
import sys

import requests
import yaml


def default_graph_file():
    here = os.path.dirname(os.path.abspath(__file__))
    return os.path.join(here, "socfb", "socfb-Reed98.mtx")


def default_analysis_file():
    here = os.path.dirname(os.path.abspath(__file__))
    return os.path.join(here, "socfb", "socfb-analysis.txt")


def load_config():
    here = os.path.dirname(os.path.abspath(__file__))
    path = os.path.normpath(os.path.join(here, "..", "..", "config.yaml"))
    with open(path) as f:
        return yaml.safe_load(f) or {}


def default_addr(service):
    here = os.path.dirname(os.path.abspath(__file__))
    ports_file = os.path.normpath(os.path.join(here, "..", "..", ".run", "social.ports"))
    cfg = load_config()
    host = cfg.get("host", "127.0.0.1")
    if not os.path.exists(ports_file):
        raise SystemExit(f"missing {ports_file}; deploy social first")
    ports = {}
    with open(ports_file) as f:
        for line in f:
            key, _, value = line.strip().partition("=")
            if key:
                ports[key] = value
    if service not in ports:
        raise SystemExit(f"missing port for {service} in {ports_file}")
    return f"{host}:{ports[service]}"


def normalize_base(addr):
    addr = addr.strip()
    if addr.startswith("http://") or addr.startswith("https://"):
        return addr.rstrip("/")
    if ":" not in addr:
        addr = addr + ":80"
    return "http://" + addr


def user_id(index):
    return f"User{index}"


def random_text(size):
    alphabet = string.ascii_lowercase
    return "".join(random.choice(alphabet) for _ in range(size))


class SocialGraph:
    def __init__(self, n):
        self.nodes = list(range(1, n + 1))
        self.followees = {node: [] for node in self.nodes}
        self.followers = {node: [] for node in self.nodes}

    def add_edge(self, src, dst):
        self.followees[src].append(dst)
        self.followers[dst].append(src)


def parse_social_graph(path):
    with open(path) as f:
        lines = [line for line in f if not line.startswith("%")]
    rows, cols, edges = lines[0].split()
    nodes = int(rows)
    if nodes != int(cols):
        raise SystemExit(f"graph is not square: {rows} x {cols}")
    edge_lines = lines[1:]
    if int(edges) != len(edge_lines):
        raise SystemExit(f"edge count mismatch: header {edges}, lines {len(edge_lines)}")
    graph = SocialGraph(nodes)
    for line in edge_lines:
        src, dst = line.split()
        graph.add_edge(int(src), int(dst))
    return graph


def write_analysis(graph, path, post_size, posts_per_user):
    counts = {node: len(graph.followers[node]) for node in graph.nodes}
    total = sum(counts.values())
    with open(path, "w") as f:
        f.write(f"Nodes: {len(graph.nodes)}\n")
        f.write(f"Total followers: {total}\n")
        f.write(f"Post size (in bytes): {post_size}\n")
        f.write(f"Number of starting posts per user: {posts_per_user}\n")
        f.write("Followers (nodes sorted by follower count):\n")
        for node, n in sorted(counts.items(), key=lambda item: item[1], reverse=True):
            f.write(f"{node} {n}\n")
    return total


def post_json(url, payload):
    with requests.post(url, json=payload, timeout=60) as resp:
        if resp.status_code != 200:
            raise RuntimeError(f"{url} returned {resp.status_code}: {resp.text}")
        return resp.json() if resp.content else None


def progress(label, done, total):
    width = 28
    filled = 0 if total == 0 else int(width * done / total)
    bar = "#" * filled + "-" * (width - filled)
    print(f"\r    {label:<8} [{bar}] {done}/{total}", end="", flush=True)
    if done >= total:
        print()


def parse_args():
    parser = argparse.ArgumentParser()
    parser.add_argument("--social-graph-file", default=default_graph_file())
    parser.add_argument("--analysis-file", default=default_analysis_file())
    parser.add_argument("--post-size", type=int, default=100)
    parser.add_argument("--number-posts-per-user", type=int, default=10)
    parser.add_argument("--social-graph", default=default_addr("social_graph"))
    parser.add_argument("--compose-post", default=default_addr("compose_post"))
    parser.add_argument("--workers", type=int, default=8)
    return parser.parse_args()


def main():
    args = parse_args()
    graph_url = normalize_base(args.social_graph)
    compose_url = normalize_base(args.compose_post)

    heartbeat = requests.get(graph_url + "/heartbeat", timeout=10)
    if heartbeat.status_code != 200:
        raise SystemExit(f"social_graph heartbeat failed: {heartbeat.status_code}")

    graph = parse_social_graph(args.social_graph_file)
    write_analysis(graph, args.analysis_file, args.post_size, args.number_posts_per_user)
    print(f"    graph    {len(graph.nodes)} users, {args.number_posts_per_user} posts/user")

    follow_url = graph_url + "/follow_multi"
    compose_multi_url = compose_url + "/compose_post_multi"
    total = len(graph.nodes)

    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = []
        for node in graph.nodes:
            payload = {
                "user_id": user_id(node),
                "follower_ids": [user_id(i) for i in graph.followers[node]],
                "followee_ids": [user_id(i) for i in graph.followees[node]],
            }
            futures.append(pool.submit(post_json, follow_url, payload))
        done = 0
        progress("follows", 0, total)
        for future in concurrent.futures.as_completed(futures):
            future.result()
            done += 1
            progress("follows", done, total)

    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = []
        for node in graph.nodes:
            payload = {
                "creator_id": user_id(node),
                "text": random_text(args.post_size),
                "number": args.number_posts_per_user,
            }
            futures.append(pool.submit(post_json, compose_multi_url, payload))
        done = 0
        progress("posts", 0, total)
        for future in concurrent.futures.as_completed(futures):
            future.result()
            done += 1
            progress("posts", done, total)

    print("    populate complete")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"populate failed: {exc}", file=sys.stderr)
        sys.exit(1)
