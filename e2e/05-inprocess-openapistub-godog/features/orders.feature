Feature: Food ordering
  Places meal orders through the downstream restaurant, stores confirmed orders, and serves stored orders by their order ID.

  @HappyPath
  Scenario: Places an order and persists the confirmed order ID
    Given the restaurant accepts orders for "margherita"
    When a customer orders "margherita"
    Then the order is confirmed for "margherita"
    And retrieving that order returns the same confirmed order
    And the restaurant received 1 order request for "margherita"

  @UnhappyPath
  Scenario: Rejects an empty meal without calling the restaurant
    When a customer submits a blank meal order
    Then the order is rejected as invalid
    And the restaurant received 0 order requests for that meal

  @UnhappyPath
  Scenario: Returns not found for an unknown order
    When a customer retrieves an unknown order
    Then the order is reported as not found

  @UnhappyPath
  Scenario: Fails with a downstream error when the restaurant is unavailable
    Given the restaurant is unavailable for "diavola"
    When a customer orders "diavola"
    Then the order fails because the restaurant is unavailable
    And the restaurant received 1 order request for "diavola"
