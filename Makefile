.PHONY: up seed

up:
	docker compose up --build

seed:
	docker compose run --rm --entrypoint ./seed bookings-api
