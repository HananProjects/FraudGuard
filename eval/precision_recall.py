import sys
import json


def prf(tp, fp, fn):
    precision = tp / (tp + fp) if (tp + fp) else float("nan")
    recall = tp / (tp + fn) if (tp + fn) else float("nan")
    f1 = 2 * precision * recall / (precision + recall) if (precision + recall) else float("nan")
    return precision, recall, f1


def main():
    tp_high = fp_high = fn_high = tn_high = 0
    tp_med = fp_med = fn_med = tn_med = 0
    total = 0
    by_pattern_caught = {}
    by_pattern_total = {}

    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            row = json.loads(line)
        except json.JSONDecodeError:
            continue
        total += 1

        anomaly = row.get("injectedAnomaly", "")
        is_fraud = bool(anomaly)
        risk = row.get("riskLevel")

        pred_high = risk == "high"
        pred_medhigh = risk in ("high", "medium")

        if is_fraud and pred_high:
            tp_high += 1
        elif not is_fraud and pred_high:
            fp_high += 1
        elif is_fraud and not pred_high:
            fn_high += 1
        else:
            tn_high += 1

        if is_fraud and pred_medhigh:
            tp_med += 1
        elif not is_fraud and pred_medhigh:
            fp_med += 1
        elif is_fraud and not pred_medhigh:
            fn_med += 1
        else:
            tn_med += 1

        if is_fraud:
            by_pattern_total[anomaly] = by_pattern_total.get(anomaly, 0) + 1
            if pred_high:
                by_pattern_caught[anomaly] = by_pattern_caught.get(anomaly, 0) + 1

    p_h, r_h, f1_h = prf(tp_high, fp_high, fn_high)
    p_m, r_m, f1_m = prf(tp_med, fp_med, fn_med)

    print(f"total transactions: {total}")
    print(f"HIGH only:   precision={p_h:.3f} recall={r_h:.3f} f1={f1_h:.3f}  (tp={tp_high} fp={fp_high} fn={fn_high} tn={tn_high})")
    print(f"MEDIUM+HIGH: precision={p_m:.3f} recall={r_m:.3f} f1={f1_m:.3f}  (tp={tp_med} fp={fp_med} fn={fn_med} tn={tn_med})")
    print("recall by anomaly pattern (HIGH threshold):")
    for pattern, tot in sorted(by_pattern_total.items()):
        caught = by_pattern_caught.get(pattern, 0)
        print(f"  {pattern}: {caught}/{tot} = {caught / tot:.3f}")


if __name__ == "__main__":
    main()
