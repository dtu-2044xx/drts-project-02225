import json
import pandas as pd
import matplotlib.pyplot as plt
import os
import sys

# Load data
with open(sys.argv[1], "r") as f:
    data = json.load(f)

# Convert to a flat structure for pandas
records = []
task_names = []
for task in data:
    task_names.append(task["name"])
    for rt in task["response_times"] or []:
        records.append({"Task": task["name"], "Response Time": rt})
task_names.sort()

df = pd.DataFrame(records)
output_folder = "./results/simulator-plots/boxplot/"
os.makedirs(output_folder, exist_ok=True)

count = 1
while True:
    if len(task_names) == 0:
        break
    excerpt_task_names = task_names[:10]
    task_names = task_names[10:]
    df_excerpt = df[df["Task"].isin(excerpt_task_names)]
    plt.figure(figsize=(8, 4))
    df_excerpt.boxplot(column="Response Time", by="Task", grid=False)
    plt.title("Response Time per Task")
    plt.suptitle("")  # Remove automatic pandas title
    plt.xlabel("Task")
    plt.ylabel("Response Time")
    plt.tight_layout()
    file_name = output_folder + sys.argv[1][sys.argv[1].rfind("/") + 1:sys.argv[1].find(".json")]
    if count != 1:
        file_name += "_" + str(count)
    plt.savefig(file_name +  ".png")
    print("Saved: " + file_name)
    plt.close()
    count += 1
