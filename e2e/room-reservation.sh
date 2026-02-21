#!/bin/sh

# httple
echo 
echo "Place a room reservation successfully"
http POST http://localhost:8080/api/v1/reservation < room-reservation-placement.json

echo "Place a room reservation with invalid payment, room should be released (compensation)"
http POST http://localhost:8080/api/v1/reservation < invalid-payment.json

echo "Place a room reservation with unavailable room"
http POST http://localhost:8080/api/v1/reservation < invalid-room-taken.json