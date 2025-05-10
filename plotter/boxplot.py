import json
import pandas as pd
import matplotlib.pyplot as plt

# Load data
with open("./results/boxplot/boxplotData.json", "r") as f:
    data = json.load(f)

# Convert to a flat structure for pandas
records = []
for task in data:
    for rt in task["response_times"]:
        records.append({"Task": task["name"], "Response Time": rt})

df = pd.DataFrame(records)

# Create boxplot
plt.figure(figsize=(8, 4))
df.boxplot(column="Response Time", by="Task", grid=False)

plt.title("Response Time per Task")
plt.suptitle("")  # Remove automatic pandas title
plt.xlabel("Task")
plt.ylabel("Response Time")
plt.tight_layout()
plt.savefig("./graphs/response_boxplot.png")
plt.close()