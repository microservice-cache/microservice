#!/usr/bin/env python3
"""Populate the hotel benchmark with batched writes."""

import argparse
import json
import os
import string
import sys

import requests
import yaml


SESSION = requests.Session()
INFO_TABLE = bytes(string.ascii_lowercase.encode()[i % 26] for i in range(256))


def here():
    return os.path.dirname(os.path.abspath(__file__))


def default_hotels_file():
    return os.path.join(here(), "data", "hotels.json")


def default_analysis_file():
    return os.path.join(here(), "data", "analysis.txt")


def load_config():
    path = os.path.normpath(os.path.join(here(), "..", "..", "config.yaml"))
    with open(path) as f:
        return yaml.safe_load(f) or {}


def default_addr(service):
    ports_file = os.path.normpath(os.path.join(here(), "..", "..", ".run", "hotel.ports"))
    cfg = load_config()
    host = cfg.get("host", "127.0.0.1")
    if not os.path.exists(ports_file):
        raise SystemExit(f"missing {ports_file}; deploy hotel first")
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
    print(f"\r    {label:<8} [{bar}] {done}/{total}", end="", flush=True)
    if done >= total:
        print()


def random_info(size):
    return os.urandom(size).translate(INFO_TABLE).decode()


def hotel_payload(hotel, info_size):
    return {
        "hotel_id": str(hotel["id"]),
        "name": hotel["name"],
        "phone": hotel["phoneNumber"],
        "location": hotel["address"]["city"],
        "rate": 100,
        "capacity": 11,
        "info": random_info(info_size),
    }


def write_analysis(path, users, hotels):
    locations = {}
    for hotel in hotels:
        city = hotel["address"]["city"]
        locations[city] = locations.get(city, 0) + 1
    total = len(hotels)
    with open(path, "w") as f:
        f.write(f"Users: {users}\n")
        f.write(f"Hotels: {total}\n")
        f.write(f"Cities: {len(locations)}\n")
        for location, count in locations.items():
            f.write(f"{location}|{count / total}\n")


def parse_args():
    parser = argparse.ArgumentParser()
    parser.add_argument("--hotels-file", default=default_hotels_file())
    parser.add_argument("--analysis-file", default=default_analysis_file())
    parser.add_argument("--users", type=int, default=100)
    parser.add_argument("--info-size", type=int, default=1000)
    parser.add_argument("--batch-size", type=int, default=200)
    parser.add_argument("--frontend", default=default_addr("frontend"))
    parser.add_argument("--user", default=default_addr("user"))
    return parser.parse_args()


def main():
    args = parse_args()
    if args.batch_size <= 0:
        raise SystemExit("batch-size must be positive")

    frontend = normalize_base(args.frontend)
    user = normalize_base(args.user)

    heartbeat = SESSION.get(frontend + "/heartbeat", timeout=10)
    if heartbeat.status_code != 200:
        raise SystemExit(f"frontend heartbeat failed: {heartbeat.status_code}")

    with open(args.hotels_file) as f:
        hotels = json.load(f)
    for i, hotel in enumerate(hotels):
        hotel["id"] = str(i)
    write_analysis(args.analysis_file, args.users, hotels)
    print(f"    data     {args.users} users, {len(hotels)} hotels")
    print(f"    batch    {args.batch_size}  info={args.info_size}B")

    users = [
        {"username": f"username{i}", "password": f"password{i}"}
        for i in range(args.users)
    ]
    post_json(user + "/register_users", {"users": users})
    progress("users", args.users, args.users)

    done = 0
    progress("hotels", 0, len(hotels))
    for batch in chunks(hotels, args.batch_size):
        post_json(
            frontend + "/store_hotels",
            {"hotels": [hotel_payload(hotel, args.info_size) for hotel in batch]},
        )
        done += len(batch)
        progress("hotels", done, len(hotels))

    print("    populate complete")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"populate failed: {exc}", file=sys.stderr)
        sys.exit(1)
