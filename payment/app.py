from flask import Flask, request, jsonify
import requests

app = Flask(__name__)

payments = []

# GET all payments
@app.route("/payments", methods=["GET"])
def get_payments():
    return jsonify(payments)

# POST create payment
@app.route("/payments", methods=["POST"])
def create_payment():
    data = request.json

    order_id = data.get("order_id")

    # 🔹 Verify order exists by calling Go Order Service
    try:
        response = requests.get(f"http://localhost:3002/orders/{order_id}")
        if response.status_code != 200:
            return jsonify({"error": "Order not found"}), 400
    except:
        return jsonify({"error": "Order service unavailable"}), 500

    payment = {
        "id": len(payments) + 1,
        "order_id": order_id,
        "status": "PAID"
    }

    payments.append(payment)

    return jsonify(payment), 201

# GET payment by ID
@app.route("/payments/<int:payment_id>", methods=["GET"])
def get_payment_by_id(payment_id):
    for payment in payments:
        if payment["id"] == payment_id:
            return jsonify(payment)
    return jsonify({"error": "Payment not found"}), 404


if __name__ == "__main__":
    print("Payment service running on port 3003")
    app.run(port=3003)