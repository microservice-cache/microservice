#!/usr/bin/env python3
"""Populate the movie benchmark with batched writes."""

import argparse
import concurrent.futures
import json
import os
import sys
import threading

import requests
import yaml


SESSION = requests.Session()
PROGRESS_LOCK = threading.Lock()


def here():
    return os.path.dirname(os.path.abspath(__file__))


def default_movies_file():
    return os.path.join(here(), "data", "movies_1_500.json")


def default_cast_file():
    return os.path.join(here(), "data", "casts_1_500.json")


def default_analysis_file():
    return os.path.join(here(), "data", "analysis.txt")


def load_config():
    path = os.path.normpath(os.path.join(here(), "..", "..", "config.yaml"))
    with open(path) as f:
        return yaml.safe_load(f) or {}


def default_addr(service):
    ports_file = os.path.normpath(os.path.join(here(), "..", "..", ".run", "movie.ports"))
    cfg = load_config()
    host = cfg.get("host", "127.0.0.1")
    if not os.path.exists(ports_file):
        raise SystemExit(f"missing {ports_file}; deploy movie first")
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


def post_json(url, payload):
    with SESSION.post(url, json=payload, timeout=60) as resp:
        if resp.status_code != 200:
            raise RuntimeError(f"{url} returned {resp.status_code}: {resp.text}")
        return resp.json() if resp.content else None


def chunks(items, size):
    for i in range(0, len(items), size):
        yield items[i : i + size]


def progress(label, done, total):
    width = 28
    filled = 0 if total == 0 else int(width * done / total)
    bar = "#" * filled + "-" * (width - filled)
    with PROGRESS_LOCK:
        print(f"\r    {label:<8} [{bar}] {done}/{total}", end="", flush=True)
        if done >= total:
            print()


def write_analysis(path, users, movies, casts):
    with open(path, "w") as f:
        f.write(f"Users: {users}\n")
        f.write(f"Movies: {len(movies)}\n")
        f.write(f"Cast members: {len(casts)}\n")
        f.write("Popularities|Titles:\n")
        for movie in movies:
            f.write(f"{movie['popularity']}|{movie['title']}\n")


def parse_args():
    parser = argparse.ArgumentParser()
    parser.add_argument("--movies-file", default=default_movies_file())
    parser.add_argument("--cast-file", default=default_cast_file())
    parser.add_argument("--analysis-file", default=default_analysis_file())
    parser.add_argument("--users", type=int, default=100)
    parser.add_argument("--batch-size", type=int, default=200)
    parser.add_argument("--movie-info", default=default_addr("movie_info"))
    parser.add_argument("--movie-id", default=default_addr("movie_id"))
    parser.add_argument("--plot", default=default_addr("plot"))
    parser.add_argument("--cast-info", default=default_addr("cast_info"))
    parser.add_argument("--user", default=default_addr("user"))
    return parser.parse_args()


def post_batches(url, key, batches, label):
    total = sum(len(batch) for batch in batches)
    done = 0
    progress(label, 0, total)
    for batch in batches:
        post_json(url, {key: batch})
        done += len(batch)
        progress(label, done, total)


def main():
    args = parse_args()
    if args.batch_size <= 0:
        raise SystemExit("batch-size must be positive")

    movie_info = normalize_base(args.movie_info)
    movie_id = normalize_base(args.movie_id)
    plot = normalize_base(args.plot)
    cast_info = normalize_base(args.cast_info)
    user = normalize_base(args.user)

    heartbeat = SESSION.get(movie_info + "/heartbeat", timeout=10)
    if heartbeat.status_code != 200:
        raise SystemExit(f"movie_info heartbeat failed: {heartbeat.status_code}")

    with open(args.movies_file) as f:
        movies = json.load(f)
    with open(args.cast_file) as f:
        casts = json.load(f)

    for i, movie in enumerate(movies):
        movie["id"] = str(i)
    write_analysis(args.analysis_file, args.users, movies, casts)
    print(f"    data     {args.users} users, {len(movies)} movies, {len(casts)} cast")
    print(f"    batch    {args.batch_size}")

    users = [
        {"username": f"username{i}", "password": f"password{i}"}
        for i in range(args.users)
    ]
    movie_infos = []
    movie_ids = []
    plots = []
    for movie in movies:
        movie_key = str(movie["id"])
        movie_infos.append(
            {
                "movie_id": movie_key,
                "movie_info": movie["title"],
                "cast_ids": [str(cast["id"]) for cast in movie.get("cast", [])[:10]],
                "plot_id": movie_key,
            }
        )
        movie_ids.append({"title": movie["title"], "movie_id": movie_key})
        plots.append({"plot_id": movie_key, "plot": (movie.get("overview") or "") * 10})
    cast_infos = [
        {
            "cast_id": str(cast["id"]),
            "name": cast.get("name") or "",
            "info": cast.get("biography") or "",
        }
        for cast in casts
    ]

    post_batches(user + "/register_users", "users", list(chunks(users, args.batch_size)), "users")

    jobs = [
        (movie_info + "/store_movie_infos", "movies", list(chunks(movie_infos, args.batch_size)), "info"),
        (movie_id + "/register_movie_ids", "movies", list(chunks(movie_ids, args.batch_size)), "ids"),
        (plot + "/write_plots", "plots", list(chunks(plots, args.batch_size)), "plots"),
    ]
    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        futures = [pool.submit(post_batches, url, key, batches, label) for url, key, batches, label in jobs]
        for future in concurrent.futures.as_completed(futures):
            future.result()

    post_batches(
        cast_info + "/store_cast_infos",
        "casts",
        list(chunks(cast_infos, args.batch_size)),
        "cast",
    )
    print("    populate complete")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"populate failed: {exc}", file=sys.stderr)
        sys.exit(1)
