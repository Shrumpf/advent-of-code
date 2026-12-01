using System.Globalization;

namespace Aoc.Common;

public readonly union Answer(long, double, string)
{
    public override string ToString() => this switch
    {
        long l => l.ToString(CultureInfo.InvariantCulture),
        double d => d.ToString(CultureInfo.InvariantCulture),
        string s => s,
    };
}
