#!/usr/bin/env python3
"""Populate the boutique catalog and supported currencies."""

import argparse
import os
import sys

import requests
import yaml


PRODUCTS = [
    {
        "id": "OLJCESPC7Z",
        "name": "Sunglasses",
        "description": "aviator",
        "picture": "/sunglasses.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 19, "nanos": 990000000},
        "categories": ["accessories"],
    },
    {
        "id": "66VCHSJNUP",
        "name": "Tank Top",
        "description": "cotton",
        "picture": "/tanktop.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 18, "nanos": 990000000},
        "categories": ["clothing"],
    },
    {
        "id": "1YMWWN1N4O",
        "name": "Watch",
        "description": "gold",
        "picture": "/watch.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 109, "nanos": 990000000},
        "categories": ["accessories"],
    },
    {
        "id": "L9ECAV7KIM",
        "name": "Loafers",
        "description": "suede",
        "picture": "/loafers.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 89, "nanos": 990000000},
        "categories": ["footwear"],
    },
    {
        "id": "2ZYFJ3GM2N",
        "name": "Hairdryer",
        "description": "ionic",
        "picture": "/hairdryer.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 24, "nanos": 990000000},
        "categories": ["hair"],
    },
    {
        "id": "0PUK6V6EV0",
        "name": "Candle Holder",
        "description": "glass",
        "picture": "/candleholder.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 18, "nanos": 990000000},
        "categories": ["decor"],
    },
    {
        "id": "LS4PSXUNUM",
        "name": "Salt & Pepper Shakers",
        "description": "ceramic",
        "picture": "/saltandpeppershakers.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 18, "nanos": 490000000},
        "categories": ["kitchen"],
    },
    {
        "id": "9SIQT8TOJO",
        "name": "Bamboo Glass Jar",
        "description": "storage",
        "picture": "/bambooglassjar.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 5, "nanos": 490000000},
        "categories": ["kitchen"],
    },
    {
        "id": "6E92ZMYYFZ",
        "name": "Mug",
        "description": "ceramic",
        "picture": "/mug.jpg",
        "priceUSD": {"currencyCode": "USD", "units": 8, "nanos": 990000000},
        "categories": ["kitchen"],
    },
]

CURRENCIES = [
    {"currencyCode": "USD", "rate": "1.0"},
    {"currencyCode": "EUR", "rate": "0.9"},
    {"currencyCode": "JPY", "rate": "110.0"},
    {"currencyCode": "CAD", "rate": "1.3"},
    {"currencyCode": "GBP", "rate": "0.8"},
]


def load_config():
    here = os.path.dirname(os.path.abspath(__file__))
    path = os.path.normpath(os.path.join(here, "..", "..", "config.yaml"))
    with open(path) as f:
        return yaml.safe_load(f) or {}


def default_addr(service):
    here = os.path.dirname(os.path.abspath(__file__))
    ports_file = os.path.normpath(os.path.join(here, "..", "..", ".run", "boutique.ports"))
    cfg = load_config()
    host = cfg.get("host", "127.0.0.1")
    if not os.path.exists(ports_file):
        raise SystemExit(f"missing {ports_file}; deploy boutique first")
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
    with requests.post(url, json=payload, timeout=30) as resp:
        if resp.status_code != 200:
            raise RuntimeError(f"{url} returned {resp.status_code}: {resp.text}")
        return resp.json() if resp.content else None


def parse_args():
    parser = argparse.ArgumentParser()
    parser.add_argument("--product-catalog", default=default_addr("product_catalog"))
    parser.add_argument("--currency", default=default_addr("currency"))
    return parser.parse_args()


def main():
    args = parse_args()
    catalog_url = normalize_base(args.product_catalog)
    currency_url = normalize_base(args.currency)

    heartbeat = requests.get(catalog_url + "/heartbeat", timeout=10)
    if heartbeat.status_code != 200:
        raise SystemExit(f"product_catalog heartbeat failed: {heartbeat.status_code}")

    post_json(currency_url + "/init_currencies", {"currencies": CURRENCIES})
    print(f"    currencies {len(CURRENCIES)}")
    post_json(catalog_url + "/add_products", {"products": PRODUCTS})
    print(f"    products   {len(PRODUCTS)}")
    print("    populate complete")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"populate failed: {exc}", file=sys.stderr)
        sys.exit(1)
