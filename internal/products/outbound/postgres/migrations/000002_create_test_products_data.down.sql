DELETE
FROM products
WHERE name IN (
               'Water', 'Bread', 'Salt', 'Tomato', 'Potato', 'Onion', 'Milk', 'Cheese', 'Butter', 'Eggs',
               'Rice', 'Pasta', 'Chicken', 'Beef', 'Pork', 'Fish', 'Apple', 'Banana', 'Orange', 'Grapes',
               'Cucumber', 'Lettuce', 'Carrot', 'Cabbage', 'Pepper', 'Strawberry', 'Blueberry', 'Raspberry',
               'Pear', 'Plum', 'Peach', 'Apricot', 'Kiwi', 'Mango', 'Avocado', 'Pineapple', 'Melon', 'Watermelon',
               'Sugar', 'Flour', 'Oil', 'Olive Oil', 'Coffee', 'Tea', 'Juice', 'Yogurt', 'Cream', 'Chocolate',
               'Biscuits'
    );
