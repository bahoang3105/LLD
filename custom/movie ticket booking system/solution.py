from typing import List, Tuple, Optional
from dataclasses import dataclass
from datetime import datetime, timedelta
from enum import Enum
from threading import Lock, Timer


@dataclass
class Seat:
    id: int
    show_id: int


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
    duration: timedelta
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
    expire_at: datetime


@dataclass
class Customer:
    id: int
    name: str
    bookings: List[int]


class PaymentService:
    def process(self, booking_id: int) -> bool:
        raise NotImplementedError


class BookingSystem:
    MAX_HOLD = 4
    venues: List[Venue]
    movies: List[Movie]
    shows: List[Show]
    customers: List[Customer]
    bookings: List[Booking]
    hold_duration: timedelta
    payment_service: PaymentService

    def __init__(
        self,
        venues: List[Venue],
        movies: List[Movie],
        shows: List[Show],
        hold_duration: timedelta,
        payment_service: PaymentService,
    ):
        self.venues = venues
        self.movies = movies
        self.shows = shows
        self.customers = []
        self.bookings = []
        self.hold_duration = hold_duration
        self.payment_service = payment_service
        self.lock = Lock()
        self.start_index = 0
        self._closed = False
        self._timer = None
        self.cleanup_expired()

    def browse(self, keyword: str) -> Tuple[List[Movie], List[Show]]:
        movies = [movie for movie in self.movies if keyword in movie.name]
        shows = [
            show
            for show in self.shows
            if any(movie.id == show.movie_id for movie in movies)
        ]
        return (movies, shows)

    def inspect_seat(self, show_id: int) -> Tuple[List[Seat], List[Seat]]:
        with self.lock:
            show = self.get_show(show_id)
            if show is None:
                raise ValueError("show does not exist")
            seats = show.seats
            available_seats = self.get_available_seats(show)
            return (seats, available_seats)

    def hold(self, customer_id: int, show_id: int, seat_ids: List[int]) -> int:
        with self.lock:
            show = self.get_show(show_id)
            customer = self.get_customer(customer_id)
            if customer is None or show is None:
                raise ValueError("customer or show does not exist")

            if len(seat_ids) == 0 or len(seat_ids) != len(set(seat_ids)):
                raise ValueError("seat_ids must not be empty or duplicated")

            available_seats = self.get_available_seats(show)
            available_ids = {seat.id for seat in available_seats}
            if any(seat_id not in available_ids for seat_id in seat_ids):
                raise ValueError("Some seats do not exist or are unavailable")

            now = datetime.now()
            hold_bookings = [
                booking
                for booking in self.bookings
                if booking.customer_id == customer_id
                and booking.state == BookingState.HOLD
                and booking.expire_at > now
            ]
            hold_seats_count = sum([len(booking.seat_ids) for booking in hold_bookings])
            if hold_seats_count + len(seat_ids) > self.MAX_HOLD:
                raise Exception(
                    f"One customer can only hold up to {self.MAX_HOLD} seat, currently they are holding {hold_seats_count}"
                )
            booking = Booking(
                len(self.bookings),
                list(seat_ids),
                show_id,
                customer_id,
                BookingState.HOLD,
                now + self.hold_duration,
            )
            self.bookings.append(booking)
            customer.bookings.append(booking.id)
            return booking.id

    def confirm(self, booking_id: int, customer_id: int) -> bool:
        with self.lock:
            booking = self.get_booking(booking_id)
            if booking is None:
                raise ValueError("booking does not exist")
            if booking.customer_id != customer_id:
                raise ValueError("customer must be the owner of the booking")
            if booking.state == BookingState.CONFIRMED:
                return True
            if booking.state != BookingState.HOLD:
                raise Exception("Booking must be on hold")
            if booking.expire_at <= datetime.now():
                booking.state = BookingState.EXPIRED
                raise Exception("hold has been expired")
            if self.payment_service.process(booking_id):
                booking.state = BookingState.CONFIRMED
                return True
            return False

    def cancel(self, booking_id: int, customer_id: int) -> bool:
        with self.lock:
            booking = self.get_booking(booking_id)
            if booking is None:
                raise ValueError("booking does not exist")
            if booking.customer_id != customer_id:
                raise ValueError("customer must be the owner of the booking")
            if booking.state == BookingState.CANCELLED:
                return True
            if booking.state != BookingState.HOLD:
                raise Exception("Booking must be on hold")
            if booking.expire_at <= datetime.now():
                booking.state = BookingState.EXPIRED
                raise Exception("hold has been expired")
            booking.state = BookingState.CANCELLED
            return True

    def get_available_seats(self, show: Show) -> List[Seat]:
        seats = show.seats
        now = datetime.now()
        show_bookings = [
            booking for booking in self.bookings if booking.show_id == show.id
        ]
        occupied_seats = [
            id
            for booking in show_bookings
            if booking.state == BookingState.CONFIRMED
            or (booking.state == BookingState.HOLD and booking.expire_at > now)
            for id in booking.seat_ids
        ]
        available_seats = [seat for seat in seats if seat.id not in occupied_seats]
        return available_seats

    def get_show(self, show_id: int) -> Optional[Show]:
        for show in self.shows:
            if show.id == show_id:
                return show
        return None

    def get_customer(self, customer_id: int) -> Optional[Customer]:
        for customer in self.customers:
            if customer.id == customer_id:
                return customer
        return None

    def get_booking(self, booking_id: int) -> Optional[Booking]:
        for booking in self.bookings:
            if booking.id == booking_id:
                return booking
        return None

    def cleanup_expired(self):
        with self.lock:
            if self._closed:
                return

            now = datetime.now()
            while self.start_index < len(self.bookings):
                booking = self.bookings[self.start_index]
                if booking.expire_at > now:
                    break
                if booking.state == BookingState.HOLD:
                    booking.state = BookingState.EXPIRED
                self.start_index += 1

            self._timer = Timer(60, self.cleanup_expired)
            self._timer.daemon = True
            self._timer.start()

    def close(self):
        with self.lock:
            self._closed = True
            if self._timer is not None:
                self._timer.cancel()
