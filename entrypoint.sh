#!/bin/sh
set -e

./migrations
exec ./app
