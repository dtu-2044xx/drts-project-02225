import json
import matplotlib.pyplot as plt

# Load JSON files
def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)

data1 = load_json("./results/Control_Unit/demand.json")
data2 = load_json("./results/Control_Unit/supply.json")

# Extract X and Y values
x1_values = [item["time"] for item in data1]
y1_values = [item["value"] for item in data1]

x2_values = [item["time"] for item in data2]
y2_values = [item["value"] for item in data2]

# Plot both datasets
plt.figure(figsize=(10, 5))
plt.plot(x1_values, y1_values, label="Demand", marker="o", linestyle="-")
plt.plot(x2_values, y2_values, label="Supply", marker="s", linestyle="--")

# Customize plot
plt.xlabel("Time (X)")
plt.ylabel("Values (Y)")
plt.title("Comparison of Two JSON Datasets (Different Time Points)")
plt.legend()
plt.grid()

# Save the plot
plt.savefig("plot.svg", format="svg") 
