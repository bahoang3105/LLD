# customers browse movies
# schedule shows at venues
# inspect the seats for one show
# place a short-lived hold for a selected seat
# confirm or cancel the booking
# a seat belong to at most one active hold or confirmed booking
# expired or cancelled holds release the seat
# duplicate confirmation treated as one
# payment failure leaves the hold active until its original expiry
# hold lasts ten minutes - a configured duration
# one customer have at most 4 seats no hold, exceed that number will be rejected

# out of scope
# external payment integration, refunds, promotions, dynamic pricing, recommendation, venue administration, distributed persistence

# Customer
# Movie and Show - MovieShow
# Venue
# Seat
# Booking

from typing import List, Optional
from dataclasses import dataclass
from enum import Enum

@dataclass
class Seat:
    id: int
    show_id: int
    booking_id: Optional[int]

@dataclass
class Movie:
    id: int
    name: str

@dataclass
class Show:
    id: int
    movie_id: int
    venue_id: int
    start_at: int
    duration: int
    seats: List[Seat]

@dataclass
class Venue:
    id: int
    name: str
    location: str

class BookingState(Enum):
    HOLD = 1
    CONFIRMED = 2
    CANCELLED = 3
    EXPIRED = 4

@dataclass
class Booking:
    id: int
    seat_ids: List[int]
    show_id: int
    customer_id: int
    state: BookingState
    expire_at: int

@dataclass
class Customer:
    id: int
    name: str
    bookings: List[int]

class BookingSystem:
    venues: List[Venue]
    movies: List[Movie]
    shows: List[Show]
    customers: List[Customer]
    bookings: List[Booking]
    hold_duration: int
    

