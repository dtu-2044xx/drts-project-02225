import json
import matplotlib.pyplot as plt
import os

# Load JSON files
def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)
    
directories = ["rta","simulator"]
for directory in directories:
    results_directory = "./results/"+directory+"/"
    for folder,subfolders,files in os.walk(results_directory):
        if folder is not results_directory:
            print("Creating plot for " + folder)
            data1 = load_json(folder+"/demand.json")
            data2 = load_json(folder+"/supply.json")

            try:
                # Extract X and Y values
                x1_values = [item["time"] for item in data1]
                y1_values = [item["value"] for item in data1]

                x2_values = [item["time"] for item in data2]
                y2_values = [item["value"] for item in data2]
            except TypeError:
                continue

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
            plt.savefig(folder+".png", format="png") 
            plt.close()
