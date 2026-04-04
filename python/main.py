def analyze_driver(speed, consistency):
    return (speed * 0.7) + (consistency * 0.3)

if __name__ == "__main__":
    score = analyze_driver(85, 90)
    print(f"Driver Score: {score}")
