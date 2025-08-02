import React, { useState, useEffect } from 'react';
import { orderAPI } from '../services/api';

const OrderHistory = ({ onClose }) => {
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchOrders();
  }, []);

  const fetchOrders = async () => {
    try {
      const response = await orderAPI.getAll();
      setOrders(response.data.orders || []);
    } catch (error) {
      console.error('Error fetching orders:', error);
      setOrders([]);
    } finally {
      setLoading(false);
    }
  };

  const ordersContent = () => {
    if (loading) return 'Loading orders...';
    
    if (!orders || orders.length === 0) {
      return 'No orders found';
    }

    return orders.map(order => 
      `Order ID: ${order.id}, Total: $${order.total_amount}, Status: ${order.status}, Date: ${new Date(order.created_at).toLocaleDateString()}`
    ).join('\n');
  };

  // Use window.alert as specified in requirements
  React.useEffect(() => {
    if (!loading) {
      window.alert(ordersContent());
      onClose();
    }
  }, [loading, orders, onClose]);

  return null; // Component doesn't render anything visible
};

export default OrderHistory;